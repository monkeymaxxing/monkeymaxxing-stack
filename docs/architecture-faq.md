# Why the Monkeymaxxing Stack is built this way

Most startup systems end up copying big-tech architecture they do not need while skipping basics like **tested backups, locked keys, and alerts that actually wake someone up**. The Monkeymaxxing Stack comes in two shapes - a **1-server setup** for side projects (about $6/mo) and a **multi-server setup** for paying customers (4+ servers, from about $24/mo) - and makes a handful of choices that look odd if you are used to default cloud architectures. Below are the actual reasons behind each choice, what each one costs you, and when it stops making sense.

For the full internal specification of every component, see [docs/design.md](design.md).

- [Why run Caddy and Cloudflare Tunnel on the app servers up to about 20 servers instead of dedicated load balancers?](#why-run-caddy-and-cloudflare-tunnel-on-the-app-servers-up-to-about-20-servers-instead-of-dedicated-load-balancers)
- [Why Caddy instead of Nginx, HAProxy, or a Rust proxy like Ferron?](#why-caddy-instead-of-nginx-haproxy-or-a-rust-proxy-like-ferron)
- [Why require Cloudflare Tunnel instead of opening port 443 directly?](#why-require-cloudflare-tunnel-instead-of-opening-port-443-directly)
- [Why run only the app in a container, and install Postgres and Caddy as plain Debian packages?](#why-run-only-the-app-in-a-container-and-install-postgres-and-caddy-as-plain-debian-packages)
- [Why plain Debian servers and MMX instead of Kubernetes?](#why-plain-debian-servers-and-mmx-instead-of-kubernetes)
- [Why Postgres by default, and not MySQL or Redis + Elasticsearch on day one?](#why-postgres-by-default-and-not-mysql-or-redis--elasticsearch-on-day-one)
- [Why pgBackRest and Backblaze B2 Compliance Lock instead of pg_dump or VPS snapshots?](#why-pgbackrest-and-backblaze-b2-compliance-lock-instead-of-pg_dump-or-vps-snapshots)
- [Why a key server (`key01`) and doubleshell instead of normal SSH keys on developer laptops?](#why-a-key-server-key01-and-doubleshell-instead-of-normal-ssh-keys-on-developer-laptops)
- [Why MMWatchdog and MMHotline instead of Prometheus/Grafana, Datadog, or PagerDuty?](#why-mmwatchdog-and-mmhotline-instead-of-prometheusgrafana-datadog-or-pagerduty)
- [Why build around a coding agent instead of a SaaS hosting platform or web control panel?](#why-build-around-a-coding-agent-instead-of-a-saas-hosting-platform-or-web-control-panel)

## Why run Caddy and Cloudflare Tunnel on the app servers up to about 20 servers instead of dedicated load balancers?

Putting `lb01` and `lb02` in front of a small app means **paying for and operating two extra servers** long before traffic asks for them. Instead, every app server runs its own [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/) (`cloudflared`) connector, dials outbound to Cloudflare, passes plain HTTP over loopback to a local [Caddy](https://caddyserver.com/) instance, and lets Caddy spread requests across the whole app pool over a [WireGuard](https://www.wireguard.com/) mesh using `least_conn` (always routing each request to the server with the fewest in-flight requests). The obvious catch is that all connectors share one Cloudflare Tunnel, so Cloudflare's edge can dump a lopsided share - even **100% of incoming traffic** - onto a single app server's connector. We tested that worst case on a 3-server Hetzner `cx23` cluster (2 vCPU, 4 GiB each) over real WireGuard, pairing Caddy and CPU-bound app workers with a local Go simulator handling `cloudflared`'s outbound TLS 1.3 post-quantum HTTP/2 tunnel transport:

- Forwarding a request over WireGuard to a peer app server adds **+0.45 ms at p50**, and raw WireGuard throughput between two `cx23` servers hits **1.17 Gbps**.
- Active health checks against 20 upstreams every 5 seconds use **0.02% CPU** and **0.01 Mbps** of WireGuard traffic.
- With **100% of 600-800 req/s** (about 52M-69M uncached requests/day) dumped onto one app server, every request succeeded with **zero HTTP errors**, and `least_conn` automatically reduced that busy ingress server's own app share by **about 12-14%** compared to an identical peer.
- That skew is not free: at 600 req/s, tunnel transport plus Caddy takes **about 27% of that single 2-vCPU server's CPU**, rising to **about 39%** with heavy 64 KiB responses moving about 523 Mbps across its network interface (including about 213 Mbps arriving from peers over WireGuard).

Once your app pool approaches **20 servers** (leaving margin below Cloudflare's 25-connector-per-tunnel limit, since each app server runs one connector) or sustained uncached bandwidth climbs into the hundreds of Mbps, the [add load-balancer servers operating guide](../skills/monkeymaxxing-stack/systems_repository_template/operating_guides/add_load_balancer_servers.md) moves ingress onto dedicated `lb01` and `lb02` servers with zero downtime.

## Why Caddy instead of Nginx, HAProxy, or a Rust proxy like Ferron?

On these servers, Cloudflare terminates public TLS at the edge, so the local proxy only takes **plain HTTP from `cloudflared` on `127.0.0.1:80`** and forwards plain HTTP to local or WireGuard peer app containers. Caddy does use about 30 MiB more baseline RAM than a C or Rust proxy and hits a lower ceiling on empty-backend benchmarks, but those numbers barely register once a real application sits behind it. Measured on a Hetzner `cx23` (2 vCPU, 4 GiB) against [Ferron](https://ferron.sh/), a Rust proxy:

- On an empty-backend microbenchmark, Ferron is roughly **2x faster** (about 15.4k-16.0k req/s vs. Caddy's 8.0k req/s).
- At **200 req/s** (about 17M requests/day per server) against a realistic 15 ms app backend, Caddy uses **about 7.8% CPU and 55 MiB RSS** with virtually identical p50 and p99 latency to Ferron - so Rust saves only **about 4% CPU and 30 MiB RSS** (<1% of a 4 GiB box).
- `cloudflared` is also written in Go and sits directly in front of the proxy on the same server, so replacing Caddy with Rust never actually gets Go out of the request path.

Open-source Nginx is out because it **does not include active HTTP health checks**. HAProxy is a strong C proxy with active health checks and reloads, but Caddy gives you **memory safety in Go**, one short Caddyfile that both humans and coding agents can read without squinting, a signed Debian APT repository, offline config checks with `caddy validate`, zero-downtime reloads over a Unix socket (no exposed loopback admin port), static site serving when needed, and **active HTTP health checks with custom `Host` and `X-Forwarded-Proto: https` headers** so Rails, Django, and Laravel do not reject or redirect the probes.

## Why require Cloudflare Tunnel instead of opening port 443 directly?

Because `cloudflared` dials outbound to Cloudflare, **none of your servers ever open a public web port**. Put Caddy straight on port 443 and your boxes sit in constant scan and attack traffic. Even the usual compromise - proxying through Cloudflare while firewalling port 443 to Cloudflare's IP ranges - still leaves a listening port on the public internet, forces you to keep IP allowlists current, and risks origin IP leaks the first time someone misconfigures a rule.

Running the tunnel through one free Cloudflare account also pairs cleanly with Cloudflare's DDoS filtering, edge caching, and [Cloudflare Access](https://www.cloudflare.com/zero-trust/products/access/) for private dashboards. You do put Cloudflare in front of your app, which means **a Cloudflare outage takes your site down with it**; for most teams, that is a much smaller risk than running exposed origins on the open internet.

## Why run only the app in a container, and install Postgres and Caddy as plain Debian packages?

Your app changes daily and brings its own language runtime, so **packaging it as a container** makes deploys and rollbacks a simple swap of one image for another. During a deploy, the new container starts beside the old one, and Caddy flips traffic over only after the app's health URL (such as `/up` or `/health`) passes.

[PostgreSQL](https://www.postgresql.org/) and Caddy change slowly and ship as **ordinary APT packages** (Postgres from Debian's repository, Caddy from Caddy's signed APT repository). Running them directly on the host means **security patches arrive through Debian's `unattended-upgrades`** and show up automatically in [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog)'s (the Stack's server monitor) update check, rather than requiring you to track and roll updated upstream container image tags by hand. That does mean you manage host OS updates and periodic reboots - handled here by `unattended-upgrades` and a tested reboot playbook - instead of treating every process on the machine as an immutable container image.

## Why plain Debian servers and MMX instead of Kubernetes?

[Kubernetes](https://kubernetes.io/) manages containers, not a whole production system. Its own ["What Kubernetes is not"](https://kubernetes.io/docs/concepts/overview/) page says so plainly: **databases, logging, monitoring, and host-level concerns are still left to you**, except now you also have a cluster control plane to operate, upgrade, and debug when something goes sideways.

The Stack handles the full production system on plain Debian Linux using [MMX](https://github.com/monkeymaxxing/mmx), a configuration-management CLI that applies Git-tracked server definitions. That gives you **zero-downtime deploys and optional load-based app scaling** from a single $6/mo server out to dozens or hundreds of servers, with no cluster control plane in the middle. Kubernetes does win if you have a platform team bin-packing dozens of independent microservices that require strict multi-tenant workload isolation - a problem most web apps never get anywhere close to.

## Why Postgres by default, and not MySQL or Redis + Elasticsearch on day one?

One Postgres database covers **relational data, background job queues (with `SKIP LOCKED`), sessions, and full-text search**. Every stateful service you leave off the diagram on day one is one less system to monitor, secure, upgrade, and back up. Postgres will not beat dedicated engines forever at every extreme workload, so if real metrics eventually demand a dedicated cache or search cluster, you add one then - not on speculation (see [Monkeymaxxing Recipes](https://github.com/monkeymaxxing/monkeymaxxing-recipes)).

Automatic failover stays just as plain. [`pg_auto_failover`](https://github.com/hapostgres/pg_auto_failover) promotes the standby replica, and standard Postgres drivers walk a multi-host connection string with `target_session_attrs=read-write` to **find the new primary on their own**, so you do not need a database proxy until connection counts justify [PgBouncer](https://www.pgbouncer.org/). MySQL is a capable database, but matching the same setup here means adding extra moving parts - a separate failover orchestrator or proxy such as Orchestrator or ProxySQL, plus different backup tooling rather than Postgres's unified WAL archiving.

## Why pgBackRest and Backblaze B2 Compliance Lock instead of pg_dump or VPS snapshots?

A nightly `pg_dump` **loses every write since the last run** and restores slowly once a database grows. Live VPS disk snapshots carry an uglier risk: snapshotting an active Postgres disk can leave you with a **crash-inconsistent image**, and those snapshots sit inside the exact same VPS account an attacker could compromise.

[pgBackRest](https://pgbackrest.org/) pairs base backups with continuous WAL archiving so you can **restore to any chosen minute or second** - right before a bad migration, for example - and a **weekly automated restore drill** restores the newest backup into a throwaway instance and runs check queries to prove it actually works. Storing backups at a separate company protects recovery if your VPS or Cloudflare account is compromised. In the multi-server setup, that takes one additional storage account on [Backblaze B2](https://www.backblaze.com/cloud-storage) with **Compliance Lock over a retention window** - a lock even the B2 account owner cannot shorten or delete early - plus a few cents a week for the temporary restore-drill server. The 1-server setup keeps accounts to two by using a locked [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/) bucket instead, which means accepting that the Cloudflare account owner can still remove R2 Bucket Lock.

## Why a key server (`key01`) and doubleshell instead of normal SSH keys on developer laptops?

Most teams leave production SSH keys and cloud API tokens sitting in developer laptop home directories. **One poisoned npm, pip, or Cargo package** - or a stolen laptop - exposes the whole company.

In the multi-server setup, each teammate gets a **locked $6/mo key server (`key01`, `key02`, and so on) behind 2FA phone codes** so every person has their own login and lock-out boundary. Yes, that costs an extra $6/mo per teammate and means typing a 6-digit phone code when opening a session, but it keeps raw credentials off laptops and out of agent memory. Your coding agent opens a time-limited SSH session to your key server: the key server **signs SSH connections to production without exposing the private key**, and a local HTTP API proxy on the key server injects cloud provider tokens so the agent can call provider APIs without ever reading them. [doubleshell](https://github.com/monkeymaxxing/doubleshell) handles the network side by running a **userspace WireGuard tunnel per SSH command** via OpenSSH's `ProxyCommand` rather than a system-wide OS VPN, so **port 22 stays closed to the public internet** with no VPN client to manage on your laptop. For side projects where that is more security than you need, the 1-server setup skips `key01` and keeps an `age`-encrypted secrets vault on your laptop.

## Why MMWatchdog and MMHotline instead of Prometheus/Grafana, Datadog, or PagerDuty?

Running [Prometheus](https://prometheus.io/), exporters, Alertmanager, and [Grafana](https://grafana.com/) saddles you with **several extra services to maintain and tune**. Handing monitoring and paging to hosted vendors like [Datadog](https://www.datadoghq.com/) or [PagerDuty](https://www.pagerduty.com/) avoids that upkeep, right up until per-host and per-seat billing climbs alongside your fleet and headcount.

[MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) is one small binary per server configured with readable YAML files. In the multi-server setup, [MMHotline](https://github.com/monkeymaxxing/mmhotline) runs on your utility server (`util01`) with an **AI triage agent that investigates alerts first**; if the triage agent cannot run or does not resolve an urgent issue within 3 minutes, the alert still wakes the person on call. To cover `util01` itself going dark, a **Cloudflare Worker with a Durable Object alarm waits for 1-minute check-ins** from `MMHotline` and pages you directly if they stop. Neither tool gives you the historical time-series graphing or cross-metric correlation of Prometheus/Grafana or Datadog, and both are younger open-source projects, so you are giving up deep historical graphs in exchange for simple alerts that actually work.

## Why build around a coding agent instead of a SaaS hosting platform or web control panel?

Hosting platforms charge steep markups on basic compute. A 2 vCPU, 4 GB server costs **about $6/mo at Hetzner or OVHcloud versus $85/mo at [Render](https://render.com/) or $150/mo at [Heroku](https://www.heroku.com/)**, and high-IOPS managed databases can run up to **about 40x the cost of bare metal** - all while locking your deployment workflow into one vendor.

Keeping your entire infrastructure as **plain files in your own Git repository**, paired with tested operating guides that Claude, Codex, Gemini, or Grok can execute and explain, automates day-2 operations while leaving **100% ownership of your servers, accounts, and data** in your hands. You are still trusting a coding agent with server operations. Secrets stay out of AI chat (entered at hidden local prompts or generated directly into the `age` vault on `key01`), and every server change runs through Git commits, dry runs, and approval before deploys, but an agent with operational access can still make mistakes if you do not review what it proposes.
