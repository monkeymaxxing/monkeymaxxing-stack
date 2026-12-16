# Why the Monkeymaxxing Stack is built this way

The whole point of the Monkeymaxxing Stack is helping your company move faster. Too many teams burn weeks and pay 10-40x more for servers copying Netflix-style infrastructure they don't need, while still missing the basics that actually save them when something breaks: tested backups, locked-down keys, and alerts that wake someone up. Because your own coding agent builds and operates the Stack in your own accounts, plain Linux servers become practical without hiring a platform team.

Next to standard cloud habits, several choices here will look odd: running the web server ([Caddy](https://caddyserver.com/)) right on the app servers, installing Postgres directly on the server instead of in a container, using two alternating ports per app for zero-downtime deploys, keeping a dedicated utility server, and skipping [Kubernetes](https://kubernetes.io/) and [Terraform](https://developer.hashicorp.com/terraform) completely. Every piece earns its keep by keeping production quiet, cheap, and easy to understand so you spend your time shipping product instead of babysitting servers.

Below is how the Stack scales as real load arrives, followed by the reasons behind each choice, what it costs you, and when to outgrow it.

## Contents

- [How the Stack scales up - and what triggers each step](#how-the-stack-scales-up---and-what-triggers-each-step)
- **Starting shape and servers**
  - [Why start with either 1 server (about $6/mo) or 4 servers (about $24/mo) instead of one default?](#why-start-with-either-1-server-about-6mo-or-4-servers-about-24mo-instead-of-one-default)
  - [Why a dedicated utility server (`util01`), and what happens if it dies?](#why-a-dedicated-utility-server-util01-and-what-happens-if-it-dies)
  - [Why build around a coding agent and your own accounts instead of a SaaS hosting platform?](#why-build-around-a-coding-agent-and-your-own-accounts-instead-of-a-saas-hosting-platform)
  - [Why Hetzner and OVHcloud as defaults, and why accept a whole-location outage?](#why-hetzner-and-ovhcloud-as-defaults-and-why-accept-a-whole-location-outage)
- **Operating system, containers, and deploys**
  - [Why Debian 13 stable instead of Ubuntu, and why replace servers instead of upgrading OS releases in place?](#why-debian-13-stable-instead-of-ubuntu-and-why-replace-servers-instead-of-upgrading-os-releases-in-place)
  - [Why run only the app in a container, and install Postgres, Caddy, and host services as plain Debian packages?](#why-run-only-the-app-in-a-container-and-install-postgres-caddy-and-host-services-as-plain-debian-packages)
  - [Why Podman Quadlets, host networking, read-only filesystems, and alternating ports (`8001`/`8002`) instead of Docker Compose, Kamal, Coolify, or Dokku?](#why-podman-quadlets-host-networking-read-only-filesystems-and-alternating-ports-80018002-instead-of-docker-compose-kamal-coolify-or-dokku)
  - [Why plain Debian servers and MMX instead of Kubernetes, Ansible, or shell scripts?](#why-plain-debian-servers-and-mmx-instead-of-kubernetes-ansible-or-shell-scripts)
- **Networking, proxy, and traffic**
  - [Why run Caddy and Cloudflare Tunnel on the app servers up to about 20 servers instead of dedicated load balancers?](#why-run-caddy-and-cloudflare-tunnel-on-the-app-servers-up-to-about-20-servers-instead-of-dedicated-load-balancers)
  - [Why Caddy instead of Nginx, HAProxy, or a Rust proxy?](#why-caddy-instead-of-nginx-haproxy-or-a-rust-proxy)
  - [Why require Cloudflare Tunnel instead of opening port 443 directly?](#why-require-cloudflare-tunnel-instead-of-opening-port-443-directly)
  - [Why `doubleshell` instead of open SSH port 22, Tailscale, or a laptop VPN?](#why-doubleshell-instead-of-open-ssh-port-22-tailscale-or-a-laptop-vpn)
  - [Why host firewalls (`ufw`) and pool-based WireGuard instead of provider firewalls or a full mesh?](#why-host-firewalls-ufw-and-pool-based-wireguard-instead-of-provider-firewalls-or-a-full-mesh)
- **Security, repositories, and CI**
  - [Why a separate private systems repository owned by `util01` (not GitHub), and why does CI never hold production SSH keys?](#why-a-separate-private-systems-repository-owned-by-util01-not-github-and-why-does-ci-never-hold-production-ssh-keys)
  - [Why a personal key server (`key01`) instead of SSH keys on developer laptops?](#why-a-personal-key-server-key01-instead-of-ssh-keys-on-developer-laptops)
  - [Why an AGE-encrypted vault in Git instead of AWS Secrets Manager, HashiCorp Vault, or Doppler?](#why-an-age-encrypted-vault-in-git-instead-of-aws-secrets-manager-hashicorp-vault-or-doppler)
- **Postgres, storage, and recovery**
  - [Why self-host Postgres (and skip MySQL, Redis, and Elasticsearch on day one)?](#why-self-host-postgres-and-skip-mysql-redis-and-elasticsearch-on-day-one)
  - [Why `pg_auto_failover` with direct driver failover instead of Patroni + `etcd` or a database proxy?](#why-pg_auto_failover-with-direct-driver-failover-instead-of-patroni--etcd-or-a-database-proxy)
  - [Why `pgBackRest`, Backblaze B2 Compliance Lock, weekly restore drills, and R2 + B2 for uploads instead of `pg_dump` or VPS snapshots?](#why-pgbackrest-backblaze-b2-compliance-lock-weekly-restore-drills-and-r2--b2-for-uploads-instead-of-pg_dump-or-vps-snapshots)
- **Monitoring and staging**
  - [Why MMWatchdog and MMHotline (with an AI triage agent) instead of Prometheus/Grafana, Datadog, Monit, or PagerDuty?](#why-mmwatchdog-and-mmhotline-with-an-ai-triage-agent-instead-of-prometheusgrafana-datadog-monit-or-pagerduty)
  - [Why optional `staging01` with seeded fake data instead of production dumps or PR preview environments?](#why-optional-staging01-with-seeded-fake-data-instead-of-production-dumps-or-pr-preview-environments)

## How the Stack scales up - and what triggers each step

With the Stack, you start small and add pieces only when a real business milestone or a measured warning justifies them. Running monthly totals below assume one admin; add about $6/mo per extra teammate for their key server.

**Early safety and redundancy (in order)**

- **1 server (`server01`, about $6/mo):** Start here for side projects and early launches run by one person where a roughly 30-minute rebuild outage is acceptable. You keep costs and moving parts tiny while still getting Postgres, backups locked against deletion, and alerts.
- **4-server multi-server base (`app001`, `db01`, `util01`, `key01` - about $24/mo):** Move here when paying customers, irreplaceable data, or a second teammate arrives. Notice this step comes before high availability: first you get credentials off laptops, move monitoring and repair tools off the machines that can fail, and store deletion-locked backups at a separate storage provider. Your app uses the exact same setup (same database, file storage, and container layout), so you never have to rewrite it.
- **Standby database (`db02`, about $30/mo total):** Usually the first redundancy add. Losing an app server is annoying; losing your primary database without failover means waiting on a backup restore. Adding `db02` gives you automatic failover with synchronous replication (meaning every write is saved to both database servers before your app gets a success response, so a crash loses zero committed data). Expect about 1 minute of write errors on a sudden primary crash and 2-6 seconds during planned maintenance.
- **Second app server (`app002`, about $36/mo total):** Once the database can fail over, a second app server means an app crash or reboot won't take the site down. [Caddy](https://caddyserver.com/) on each app server spreads requests across both servers.

**Capacity steps (in whichever order your app hits them)**

Before multiplying servers, check whether a missing database index is causing the load. Renting bigger hardware just to scan whole tables on every request is an expensive habit. Once your queries are sane, resize your existing servers upward - all the way to dedicated bare-metal hardware - before adding more machines, because fewer boxes are simpler to coordinate. After that, add whichever piece your app triggers first:

- **More app servers (`app003`, `app004`, ...):** Add another app server when app CPU stays above 70% for 15 minutes (leaving one server's worth of failover headroom). You can add it manually with an operating guide or turn on opt-in autoscaling (with hard min and max limits you set), which scales back down only after a full week of low peak load.
- **[PgBouncer](https://www.pgbouncer.org/) (connection pooling):** Add PgBouncer so many app workers can share a smaller pool of Postgres connections when active connections pass 70% of Postgres's limit, or before adding an app server that would push connections past that limit.
- **Dedicated jobs servers (`jobs001`, ...):** Move background jobs onto their own servers once jobs start competing with customer web requests for CPU.
- **Database read replicas:** Add read replicas and a read pool in your app when database CPU warns and most of the load is reads. Keep requests that must immediately read back data a user just saved (read-after-write flows) on the primary database, since replicas can lag behind by a few milliseconds.
- **Dedicated load balancers (`lb01`, `lb02`):** Move incoming web traffic off the app servers around 20 app servers to stay under [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/)'s 25-connector limit per tunnel, or earlier if sustained uncached bandwidth climbs into the hundreds of Mbps.

*More detail: [Day-to-day operation](day-to-day-operation.md), [Self-hosting cost breakdown](https://monkeymaxxing.com/guides/self-hosting-cost/), and [Owning and colocating vs. leasing bare metal](https://monkeymaxxing.com/guides/owning-and-colocating-servers/).*

## Starting shape and servers

### Why start with either 1 server (about $6/mo) or 4 servers (about $24/mo) instead of one default?

Pick your starting shape by what happens if a machine dies, not by traffic volume alone. Paying customers, irreplaceable data, multiple admins, and tolerable downtime are what matter. Several jobs can share one server until the stakes justify pulling them apart.

The 1-server setup (`server01`, about $6/mo) uses two accounts: your VPS provider and Cloudflare. One box runs your apps, [Caddy](https://caddyserver.com/), Postgres 17, backups to a locked [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/) object-storage bucket, and monitoring. You accept clear limits in return for the simplicity. If the server dies, the site stays down until you rebuild, which takes about 30 minutes. Your encrypted secrets vault (using [AGE](https://age-encryption.org/)) lives on your laptop, and alerts go straight to your phone with no AI triage agent investigating first. R2 Bucket Lock stops a compromised server from deleting backups, but unlike Backblaze B2's Compliance Lock in the multi-server setup, someone who takes over your Cloudflare account could still turn off the lock and wipe them.

The 4-server base (about $24/mo) adds [Backblaze B2](https://www.backblaze.com/cloud-storage) as a third account and splits the roles apart: a replaceable app server (`app001`), the database (`db01`), operations and repair tools (`util01`), and your personal key server (`key01`, in another location). Keep in mind that this base still has one app server and one database server. Adding `db02` gives database failover (about $30/mo), adding `app002` gives app redundancy (about $36/mo), and each extra teammate adds about $6/mo for a key server.

Both shapes share the exact same app contract: Postgres, R2 file uploads, a `Containerfile` (the same format as a `Dockerfile`), a health-check URL like `/health` or `/up`, and standard `PORT` and `WEB_CONCURRENCY` environment variables. Moving from one server to many builds the new fleet beside the old server and cuts over Postgres with a short write pause. You never have to rewrite your app.

*More detail: [1-server guide](https://monkeymaxxing.com/guides/one-server/) and [Self-hosting cost breakdown](https://monkeymaxxing.com/guides/self-hosting-cost/).*

### Why a dedicated utility server (`util01`), and what happens if it dies?

If you put monitoring, backups, and repair tools on `app001` or `db01`, losing that server wipes out the exact tools you need to notice the failure and fix it.

`util01` puts all of your management, monitoring, and repair tools on one $6/mo machine. It holds the [MMX](https://github.com/monkeymaxxing/mmx) server-management controller, the main Git copy of your systems repository, the [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) monitoring hub, [MMHotline](https://github.com/monkeymaxxing/mmhotline) (the on-call alerting tool and its AI triage agent), and the [`pg_auto_failover`](https://github.com/hapostgres/pg_auto_failover) monitor that watches Postgres for crashes. It also runs weekly backup restore drills, nightly copies of your uploaded files from [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/) to [Backblaze B2](https://www.backblaze.com/cloud-storage), and daily checks that your live servers still match Git.

No customer request and no normal database query ever touches `util01`. If it dies, your site keeps running. You still find out fast: app and database servers send alerts straight to [Pushover](https://pushover.net/) (an emergency push-notification app) after 2 minutes, and an outside [Cloudflare Worker](https://workers.cloudflare.com/) check wakes the on-call person after 5 minutes and the backup person after 10.

We skip a standby `util02` on purpose. Keeping a backup controller machine in sync adds failover complexity and risks split-brain bugs (where two copies disagree on who is in charge) for a server that handles zero customer traffic. Instead, any key server (`key01`) can run MMX directly to rebuild `util01` from Git. While `util01` is down, automatic database failover and AI triage pause until you rebuild it, and any commits pushed only to `util01` since a key server last pulled from it can be lost.

### Why build around a coding agent and your own accounts instead of a SaaS hosting platform?

Hosting platforms charge steep markups to wrap plain Linux servers in a dashboard and lock your deploy workflow to one vendor. A 2 vCPU, 4 GB server costs about $6/mo at [Hetzner](https://www.hetzner.com/) or [OVHcloud](https://www.ovhcloud.com/), compared to $85/mo at [Render](https://render.com/) or $150/mo at [Heroku](https://www.heroku.com/). At database scale, the gap gets even wider, reaching 13-39x on bare metal versus managed cloud databases; the [Postgres section below](#why-self-host-postgres-and-skip-mysql-redis-and-elasticsearch-on-day-one) breaks down those numbers.

Plain files in your own Git repository plus tested operating guides let Claude, Codex, Gemini, or Grok build and operate your servers while you keep 100% ownership of every account, server, and byte of data.

There is a real trade-off: you are trusting the coding agent you choose with real server operations, and you decide how much autonomy to give it. Depending on how you configure it, the agent can handle a lot of routine work on its own. Secrets stay out of AI chat because they are entered at hidden prompts or generated directly into your encrypted secrets vault using [AGE](https://age-encryption.org/). Production deploys wait for human approval by default, and changes go through Git commits and `mmx dryrun` previews (which show what will change before touching any server) via [MMX](https://github.com/monkeymaxxing/mmx). Even with those guardrails, an authorized agent can still break production if you give it broad autonomy or approve changes without checking.

*Full comparisons: [Heroku](https://monkeymaxxing.com/compare/heroku/), [Render](https://monkeymaxxing.com/compare/render/), [Railway](https://monkeymaxxing.com/compare/railway/), [Fly.io](https://monkeymaxxing.com/compare/fly/), [Vercel](https://monkeymaxxing.com/compare/vercel/), [DIY VPS](https://monkeymaxxing.com/compare/diy-vps/), and [Self-hosting cost breakdown](https://monkeymaxxing.com/guides/self-hosting-cost/).*

### Why Hetzner and OVHcloud as defaults, and why accept a whole-location outage?

The Stack scales from cheap VPSes to bigger VPSes to dedicated bare-metal hardware without changing architecture. Both [Hetzner](https://www.hetzner.com/) and [OVHcloud](https://www.ovhcloud.com/) cover that full path: Hetzner offers bare-metal servers in Europe alongside VPSes in Europe, the US, and Singapore, while OVHcloud offers bare metal across Europe, North America, and Asia-Pacific. Between those two defaults, you have a clear growth path to dedicated hardware in your region. Because the servers are plain Debian managed from Git, you can also run on or move to any Debian-capable provider once your coding agent adapts the thin provider scripts to that provider's API.

Accepting a whole-location outage instead of keeping a live standby copy of your fleet in a second data-center location by default is a deliberate call. Running live across two regions doubles hardware cost, slows down database writes while data travels between regions, and forces you to guard against two database primaries accepting conflicting writes at once. For most businesses, it is far saner to rebuild in another location if a whole data center ever goes dark. Everything you need lives outside that data center: Git, your recovery credentials, your container image registry, your deletion-locked [Backblaze B2](https://www.backblaze.com/cloud-storage) database backups, and your [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/) or B2 uploads. A full 4-server rebuild with a small database took about 80 minutes in testing (larger databases take longer), and `key01` already lives in a separate location so your admin access stays online during a rebuild.

## Operating system, containers, and deploys

### Why Debian 13 stable instead of Ubuntu, and why replace servers instead of upgrading OS releases in place?

Security-patch coverage decided the OS. On Ubuntu, [Podman](https://podman.io/) (the container engine), [`pgBackRest`](https://pgbackrest.org/) (the Postgres backup tool), and [`pg_auto_failover`](https://github.com/hapostgres/pg_auto_failover) (the Postgres failover tool) sit in Ubuntu's community-maintained `universe` package repository, where Canonical puts security patches behind [Ubuntu Pro](https://ubuntu.com/pro). Ubuntu Pro is free for up to 5 personal machines and paid beyond that. In Stack testing on Ubuntu 26.04, a security fix for a container-build tool ([Buildah](https://buildah.io/)) sat behind Ubuntu Pro, invisible to normal APT and [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) checks, and critical fixes lagged weeks behind Debian. Debian 13's regular security support covers all of them under normal APT checks. We don't rely on Debian's extended LTS window because a separate volunteer team covers fewer packages there, and MMWatchdog warns you 180 days before Debian 13's regular security support ends.

You never run major OS upgrades in place. Instead, you replace servers with fresh ones so years of old config cruft never pile up. Day to day, automatic security installs (`unattended-upgrades`) stay separate from service restarts, and database servers hold back Postgres, `pg_auto_failover`, [PgBouncer](https://www.pgbouncer.org/), and the kernel for ordered replica-first updates.

The Stack stops Debian's `needrestart` tool from automatically restarting [Caddy](https://caddyserver.com/), `cloudflared` (the Cloudflare Tunnel daemon), or your web containers after package updates, because those abrupt restarts dropped requests for about 4 seconds in testing. When a server needs a reboot, production pools with more than one server reboot one machine at a time during a weekly window, only after a peer passes health checks. Single-server production pools wait for a person to approve the reboot so they don't trigger a surprise outage, while `staging01` reboots automatically.

### Why run only the app in a container, and install Postgres, Caddy, and host services as plain Debian packages?

Your app changes every day and brings its own language runtime. Putting the app in a container tagged with its Git commit makes deploys and rollbacks a clean image swap, with old images kept on disk for a week.

Postgres, [`pg_auto_failover`](https://github.com/hapostgres/pg_auto_failover), [`pgBackRest`](https://pgbackrest.org/), [Podman](https://podman.io/), and [WireGuard](https://www.wireguard.com/) (the encrypted private network between your servers) move slowly and come from Debian 13, while [Caddy](https://caddyserver.com/) and `cloudflared` come from their vendors' own signed Debian APT repositories. Running them directly on the host instead of in containers gives five real wins:

- **Automatic security visibility:** [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) checks Debian packages for security updates and known exploited flaws automatically, and vendor APT packages update through `unattended-upgrades`. Putting Postgres or Caddy in containers hides upstream vulnerabilities behind image tags you have to watch, rebuild, and redeploy yourself.
- **Safe, ordered database updates:** Running Postgres on the host lets the Stack's update guide patch replicas first, switch the primary cleanly with only a 2-6 second write pause, and then patch the old primary. Container image swaps can't coordinate that order, and restarting database servers out of order (rebooting the primary before its standby) stalled failover and hung writes for over 7 minutes in our tests.
- **Clean host integration for Postgres:** Postgres listens directly on its private WireGuard IP address, sizes memory cleanly from host RAM, and keeps per-server tuning outside the data directory so replica syncs never overwrite it. Local backup and monitoring tools connect over a local Unix socket (direct on-machine communication without going through a network port or a container storage layer).
- **Free local binaries for backups and restore drills:** `pgBackRest` runs on every database server so backups follow the primary after failover. On the 1-server setup, the restore drill starts a throwaway Postgres instance using Debian's installed binaries at $0 extra server cost.
- **One service manager for everything:** Standard Linux tools (`systemctl` for service status and `journalctl` for logs) inspect Postgres, Caddy, `cloudflared`, and your app containers the exact same way.

What you give up is version independence and reboot-free hosts. Postgres major versions move with Debian releases, and hosts need scheduled reboots. Postgres 17 on Debian 13 gets security updates until November 2029, and MMWatchdog warns you 180 days before Debian 13's regular security window ends so you have months to plan the move to the next Debian release.

### Why Podman Quadlets, host networking, read-only filesystems, and alternating ports (`8001`/`8002`) instead of Docker Compose, Kamal, Coolify, or Dokku?

[Podman](https://podman.io/) ships in Debian 13 with no long-running root Docker daemon. [Quadlet](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html) unit files turn every app container into a normal systemd service with standard restarts, boot ordering, and `journald` logs.

- **Rootful Podman with user namespaces and [AppArmor](https://apparmor.net/):** User namespaces map user IDs inside the container to unprivileged IDs on the server (so even root inside the container has no root powers on the host), and AppArmor restricts which files and actions the container process can touch. The Stack runs rootful Podman with automatic user-namespace mapping, a custom AppArmor profile, dropped Linux privileges, and privilege escalation blocked. On Debian, rootless Podman disables AppArmor profiles, so this setup is what keeps both isolation layers active.
- **Host networking with two alternating ports (`8001`/`8002`):** Container traffic obeys the server's own [`ufw`](https://launchpad.net/ufw) firewall and [WireGuard](https://www.wireguard.com/) rules directly, with no separate container routing layer. This also avoids Docker's well-known trap where publishing a container port silently rewrites Linux firewall rules and exposes that port to the public internet right past `ufw`. Because two releases sharing the host network can't listen on the same port at once, each app alternates between two ports during deploys while [MMX](https://github.com/monkeymaxxing/mmx) tracks the live port.
- **Read-only container filesystem with in-memory temp folders:** Accidental local disk writes crash right away in staging instead of silently disappearing on the next deploy or breaking when you add a second app server. Data goes in Postgres; uploaded files go in [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/).
- **Strict zero-downtime deploy checks:** Before pulling an image, a deploy verifies there is enough free RAM for two live copies of your app plus 10% headroom, and health checks must test Postgres. Database migrations run forward-only while old code keeps serving traffic, with a 5-second lock wait limit so a migration can't queue behind a slow query and freeze the whole site. Rollbacks swap only the image without reversing migrations, and the previous release's static assets stay mounted so users with open browser tabs don't hit 404 errors mid-deploy.
- **Why not [Docker Compose](https://docs.docker.com/compose/), [Kamal](https://kamal-deploy.org/), [Coolify](https://coolify.io/), or [Dokku](https://dokku.com/):** Docker Compose is single-host and stops old containers before starting replacements. Kamal handles zero-downtime app deploys well - the Stack uses the same side-by-side swap - but it deploys over SSH from laptops and leaves database recovery, monitoring, alerts, and host security to you. Coolify stores every server's SSH keys and config in a central panel database you have to back up, and Dokku keeps settings scattered across individual servers.

In exchange, Quadlets are less familiar than Compose files, there is no web GUI, and your app has to read `PORT` and keep no permanent files on local disk.

*Full comparisons: [Docker Compose](https://monkeymaxxing.com/compare/docker-compose/), [Kamal](https://monkeymaxxing.com/compare/kamal/), [Coolify](https://monkeymaxxing.com/compare/coolify/), and [Dokku](https://monkeymaxxing.com/compare/dokku/).*

### Why plain Debian servers and MMX instead of Kubernetes, Ansible, or shell scripts?

[Kubernetes](https://kubernetes.io/) manages containers, not a whole production system. Its own "What Kubernetes is not" page notes that databases, logging, monitoring, and host care remain your job - except now you also operate, upgrade, and debug a cluster control plane. Kubernetes makes sense for a platform team packing dozens of isolated microservices onto shared hardware. Most web apps never need that.

Plain shell scripts fail at the other extreme. You can write checks that skip work already done and dry-run previews in shell, but you end up hand-writing and maintaining all that plumbing on every task.

[MMX](https://github.com/monkeymaxxing/mmx) keeps what works in [Ansible](https://www.ansible.com/) - a server inventory, ordered playbooks, reusable roles, and `mmx dryrun` previews - while removing the friction that slows down humans and coding agents. It is a single Go binary with no Python needed on your controller machine or on the servers, and it tested 4-17x faster than tuned Ansible across 100-1,000 servers. It remembers pending service reloads if a run dies mid-way, removes duplicate ways to do the same job (one `shell` task instead of `command` versus `shell`), and groups identical server outputs so failures stand out. If a bad [WireGuard](https://www.wireguard.com/) edit cuts off the controller machine for 2 minutes, MMX rolls it back automatically. Servers are created with thin provider scripts rather than a separate state-file tool like Terraform, leaving your server inventory in Git as the record. MMX is younger than Ansible or [Salt](https://saltproject.io/), which is the main thing you give up.

*Full comparisons: [Kubernetes](https://monkeymaxxing.com/compare/kubernetes/), [AWS ECS](https://monkeymaxxing.com/compare/aws-ecs/), [MMX vs. Ansible](https://github.com/monkeymaxxing/mmx#if-youve-used-ansible), and [Moving from Ansible or Salt](https://monkeymaxxing.com/mmx/how-to/move-from-ansible-or-salt/).*

## Networking, proxy, and traffic

### Why run Caddy and Cloudflare Tunnel on the app servers up to about 20 servers instead of dedicated load balancers?

Putting `lb01` and `lb02` in front of a small app means paying for and operating two extra servers long before your traffic actually needs them. Instead, each app server runs its own `cloudflared` connector with routes stored in Git rather than Cloudflare's dashboard. It connects outbound to [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/), passes plain HTTP over loopback (local-only traffic that never leaves the server) to local [Caddy](https://caddyserver.com/), and lets Caddy spread requests across all app servers over [WireGuard](https://www.wireguard.com/).

Caddy picks whichever app server has the fewest active requests running through that Caddy (`least_conn`), which carried about 1.5x more load than round-robin on unequal servers in testing. Active health checks run every 5 seconds, skipping a failing server for 2 seconds and retrying for up to 15 seconds.

Because all connectors share one Cloudflare Tunnel, Cloudflare's edge can send a lopsided share - even 100% of traffic - to a single app server. We tested that worst case on a 3-server [Hetzner](https://www.hetzner.com/) `cx23` cluster (2 vCPU, 4 GiB each) over real WireGuard, running encrypted tunnel traffic, Caddy, and CPU-bound app workers:

- **WireGuard overhead:** Forwarding a request over WireGuard to a peer app server adds +0.45 ms at the median (p50), and raw WireGuard throughput between two `cx23` servers reaches 1.17 Gbps.
- **Health checks:** Active health checks across 20 app servers every 5 seconds use 0.02% CPU and 0.01 Mbps.
- **100% traffic skew:** Sending all 600-800 req/s (about 52M-69M uncached requests/day) to one app server produced zero failed requests, and `least_conn` naturally shifted about 12-14% of app work off the busy server onto its peers.
- **CPU cost on the receiving server:** Tunnel traffic plus Caddy takes about 27% of that 2-vCPU server at 600 req/s, rising to about 39% with heavy 64 KiB responses moving about 523 Mbps across its network interface (including about 213 Mbps over WireGuard).

Around 20 app servers - leaving headroom below Cloudflare's 25-connector tunnel limit - or earlier if sustained uncached bandwidth climbs into the hundreds of Mbps, the Stack's operating guide moves incoming web traffic onto dedicated `lb01` and `lb02` servers with zero downtime.

### Why Caddy instead of Nginx, HAProxy, or a Rust proxy?

Cloudflare handles public HTTPS encryption at its edge, so the local reverse proxy only takes plain HTTP from `cloudflared` on loopback and forwards plain HTTP to local or [WireGuard](https://www.wireguard.com/) app containers. [Caddy](https://caddyserver.com/) uses about 30 MiB more baseline RAM than a C or Rust proxy and tops out lower on empty-backend benchmarks, which barely registers behind a real app. Measured on a [Hetzner](https://www.hetzner.com/) `cx23` (2 vCPU, 4 GiB) against a Rust reverse proxy:

- **Empty-backend microbenchmark (no real app work):** The Rust proxy is roughly 2x faster (about 15.4k-16.0k req/s versus Caddy's 8.0k req/s).
- **Realistic app traffic:** At 200 req/s (about 17M requests/day per server) against a realistic 15 ms app backend, Caddy uses about 7.8% CPU and 55 MiB of RAM (RSS) with virtually identical median (p50) and tail (p99) latency. Rust saves only about 4% CPU and 30 MiB of RAM (RSS), which is under 1% of a 4 GiB server.
- **Go stays in the request path anyway:** `cloudflared` is also written in Go and sits right in front of the proxy on the same box, so replacing Caddy with Rust never removes Go from the request path.

Open-source [Nginx](https://nginx.org/) lacks active HTTP health checks (probing app servers in the background requires paid Nginx Plus). [HAProxy](https://www.haproxy.org/) is a strong C proxy with active checks and reloads, but Caddy gives you memory safety in Go and a short Caddyfile that humans and coding agents read easily. The Stack installs Caddy from Caddy's own signed Debian APT repository instead of Debian's built-in package (which is stuck on Caddy 2.6.2 from 2022), so you get current, actively maintained Caddy versions while still getting normal APT updates. You also get offline config validation, static site serving when needed, and zero-downtime reloads over a local Unix socket file instead of a network port, so app containers sharing the host network can't touch Caddy's admin controls. Caddy's active health checks also send custom `Host` and `X-Forwarded-Proto: https` headers so frameworks like Rails, Django, and Laravel don't reject or redirect health-check requests.

### Why require Cloudflare Tunnel instead of opening port 443 directly?

`cloudflared` connects outbound to [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/) with post-quantum encryption enabled, so none of your servers open a public web port. Exposing [Caddy](https://caddyserver.com/) on port 443 sends nonstop scan and attack traffic straight onto your servers, and puts public-facing HTTPS and HTTP parsing bugs on your machines instead of stopping them at Cloudflare's edge. Even the usual compromise - proxying through Cloudflare while firewalling port 443 to Cloudflare's IP ranges - leaves a listening port on the internet, forces you to keep IP allowlists current, and risks exposing your server's real IP address the first time a firewall rule falls out of date.

One free Cloudflare account also gives you DDoS filtering, edge caching, and [Cloudflare Access](https://www.cloudflare.com/zero-trust/products/access/) for private dashboards. The price is a hard dependency: Cloudflare is required in front of the Stack, so when Cloudflare goes down, your site goes down with it.

*More detail: [Zero open ports guide](https://monkeymaxxing.com/guides/zero-open-ports/).*

### Why `doubleshell` instead of open SSH port 22, Tailscale, or a laptop VPN?

Even with strong SSH keys, leaving port 22 open lets anyone on the internet send traffic straight to your SSH server. Keys only protect login, not bugs in the SSH server code that handles incoming connections before login even starts. [`doubleshell`](https://github.com/monkeymaxxing/doubleshell) fixes this by using OpenSSH's `ProxyCommand` setting (which tells `ssh` to route its connection through a helper program) to open a temporary, encrypted [WireGuard](https://www.wireguard.com/) tunnel just for that single command. It connects over UDP port 443 and redirects internally to port 51820 on the server. Many hotel, cafe, and corporate networks block non-standard ports like 51820 while allowing port 443 (the standard HTTPS port) through. Port 22 stays closed, there is no laptop-wide VPN to fight a work VPN over routes or DNS, and normal `ssh`, `scp`, and `rsync` keep working. It is also completely independent of [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/), so you can still reach your servers when Cloudflare is down.

[Tailscale](https://tailscale.com/) solves a broader problem - connecting all your devices into a mesh network and relaying traffic through restrictive firewalls - which adds an outside coordination service and account. Self-hosting [Headscale](https://headscale.net/) (the open-source Tailscale server) just hands you another service to operate and recover. For admin SSH alone, direct WireGuard peer definitions in Git keep production access inside your own repository, and `doubleshell` works alongside Tailscale if you already use it elsewhere. You do have to install the `doubleshell` client binary, your network needs outbound UDP, and if WireGuard breaks you fall back to your provider's web console using the emergency root password.

*Full comparisons: [doubleshell vs. SSH port 22](https://monkeymaxxing.com/compare/doubleshell-vs-ssh-port-22/) and [doubleshell vs. Tailscale](https://monkeymaxxing.com/compare/doubleshell-vs-tailscale/).*

### Why host firewalls (`ufw`) and pool-based WireGuard instead of provider firewalls or a full mesh?

The [WireGuard](https://www.wireguard.com/) network isn't a blind full mesh where every server can talk to every other server. Which servers can peer with which comes from one table in your server inventory: app servers peer with each other only while they handle incoming web traffic, `staging01` peers only with `util01` and key servers for SSH, the temporary `restore01` server used for backup restore drills peers only with `util01`, and laptops peer only with their personal key server - never directly with production.

Host [`ufw`](https://launchpad.net/ufw) rules are generated alongside that peer table, plus admin SSH and monitoring rules. That keeps peering and firewall rules in sync without tying you to a cloud provider's firewall API. The only public ports open on any server are WireGuard UDP 51820 and UDP 443, which redirects to 51820. Cloud providers run a special internal address (`169.254.169.254`, the cloud metadata IP) that hands out first-boot setup data and keys from `cloud-init` to any process on the server; the host firewall blocks outbound requests to that address so a compromised app container can't read them. The firewall also turns off stateful connection tracking for WireGuard peer traffic. With connection tracking on, reloading firewall rules in our tests left servers stuck sending packets to a stale port for over 12 minutes; turning it off prevents that hang.

## Security, repositories, and CI

### Why a separate private systems repository owned by `util01` (not GitHub), and why does CI never hold production SSH keys?

Your app repository and your infrastructure have different jobs and change on different schedules. Your app repo holds source code, tests, and container image builds. Your systems repo holds releases, server inventory, server configuration, operating guides, and encrypted secrets. Keeping them separate lets multiple apps share one infrastructure setup, and it keeps infrastructure reviews out of the daily noise of app commits.

The bigger reason is limiting how much damage a single break-in can do. Giving production SSH keys to CI means one compromised build runner or Git-host account can deploy straight onto your production servers. That puts a lot of trust in a third-party build system.

The Stack separates those roles cleanly:

- **Authoritative repo on `util01`:** In the multi-server setup, the main copy of your systems repo lives on your utility server (`util01`) as a locked bare Git repo (a central Git remote with no checked-out working files, the same way GitHub stores repos). It refuses force pushes and branch deletions, automatically rejects commits containing accidental secrets using a [`gitleaks`](https://github.com/gitleaks/gitleaks) check, and runs [MMX](https://github.com/monkeymaxxing/mmx) (the server configuration tool) directly on `util01` behind one lock, so two changes never collide and a long deploy keeps finishing even if your laptop goes to sleep.
- **GitHub or GitLab is a one-way backup:** Your Git host holds only an unread backup copy of the systems repo. If someone breaks into your Git host, they cannot push server config changes through that backup. Even [MMHotline](https://github.com/monkeymaxxing/mmhotline) (the alert and AI triage tool) restricts its triage agent to committing investigation notes and one-time repair playbooks, so malicious instructions hidden inside your app's logs cannot trick the AI triage agent into rewriting your server configuration.
- **CI builds images, never deploys:** CI never holds production SSH keys, write keys for the systems repo, or your secrets-vault passphrase. GitHub Actions tests your app and publishes a container image tagged with the Git commit. Your app servers pull that image with a read-only token, and deploys happen only when your coding agent commits the new image tag to the systems repo and runs MMX on `util01`. CI is optional too - building container images locally works just fine.

You do give up a couple of conveniences. There is no automatic push-to-deploy without an agent step, and no default GitHub pull-request gate on infrastructure changes. Keep one security boundary in mind, too: if your Git host builds your app images and an attacker compromises your app repo or CI pipeline, deploying that poisoned image later will still run their code on your app servers.

### Why a personal key server (`key01`) instead of SSH keys on developer laptops?

Everyday developer laptops are risky places to store production credentials. Between untrusted dependencies, browser extensions, and random local experiments, your home directory sits right next to a lot of code you never audited. One poisoned npm, pip, or Cargo package - or one stolen laptop - exposes every production SSH key and cloud token sitting on disk. Telling everyone to carry a second dedicated laptop for production sounds clean on paper, but most teams find it too painful to stick with.

In the multi-server setup, each teammate gets a locked $6/mo key server (`key01`, `key02`, and so on) hosted in a separate data-center location from production. Access requires a 6-digit 2FA phone code, with a 60-minute idle timeout and a 10-hour session cap, giving each person their own login and lockout boundary. Your coding agent connects through that time-limited session. The key server signs SSH connections to production without ever exposing the private key to your laptop or the agent. A local API proxy on the key server injects your cloud provider tokens into outgoing API calls, so the agent can create or resize servers without ever seeing the raw token values.

Be clear about what `key01` does not stop. It will not save you from an untrusted coding agent, or from malware that hijacks your laptop while a 2FA session is already open. A key server stops persistent credential theft off your disk, not misuse of an already unlocked session. Each key server also adds about $6/mo per teammate and means typing a 6-digit phone code to open a session. If that is overkill for a side project, the 1-server setup skips `key01` and keeps your encrypted secrets vault (using [AGE](https://age-encryption.org/)) right on your laptop.

*More detail: [No production keys on laptops](https://monkeymaxxing.com/guides/no-production-keys-on-laptops/).*

### Why an AGE-encrypted vault in Git instead of AWS Secrets Manager, HashiCorp Vault, or Doppler?

Plaintext secrets in source code or container images spread to every Git clone and build. Dumping every secret onto every server is not much better, because one compromised app server turns into a breach of your whole system. On the other hand, adopting [AWS Secrets Manager](https://aws.amazon.com/secrets-manager/), [HashiCorp Vault](https://www.vaultproject.io/), or [Doppler](https://www.doppler.com/) means adding another account or live service you have to pay for, secure, maintain, and bring back online during an outage.

The Stack keeps secrets in one encrypted file (using [AGE](https://age-encryption.org/), a simple modern file-encryption tool) inside your systems repo, so your credentials travel right alongside the configuration you need to rebuild your servers. When [MMX](https://github.com/monkeymaxxing/mmx) configures your fleet, it decrypts the vault and copies only the keys each server role actually needs. App servers get app keys. Database servers get backup keys. Staging gets its own isolated app, database, and tunnel keys on `staging01`. File permissions stay locked down, secret values stay masked in command diffs, and your coding agent sees the key names without ever seeing the raw values you type at hidden setup prompts.

An encrypted file in Git will not give you a centralized log showing every time a secret was read. Rotating a secret takes a commit and an MMX run, and you still have to guard your vault passphrase and utility server (`util01`) carefully. For most small and medium teams, those are much simpler problems than operating a dedicated secrets cluster.

## Postgres, storage, and recovery

### Why self-host Postgres (and skip MySQL, Redis, and Elasticsearch on day one)?

Managed database pricing looks cheap on a hobby tier, then climbs fast once you need real hardware. In November 2026 comparisons, a 2 vCPU / 4 GB [AWS RDS](https://aws.amazon.com/rds/) instance runs about $50/mo Single-AZ (no standby), or about $100/mo Multi-AZ (with a standby). [Supabase](https://supabase.com/) Pro with 4 GB of RAM and 7-day point-in-time recovery runs $175/mo before you even pay for app hosting. Compare that to a $6/mo VPS.

At larger sizes, the gap gets huge. A roughly $91/mo [Hetzner](https://www.hetzner.com/) bare-metal NVMe server compares to about $1,145/mo for Single-AZ RDS (about 13x) or about $3,560/mo for AWS EC2 paying for 50,000 provisioned IOPS (disk read/write operations per second) on AWS's `io2` storage (about 39x). With local NVMe drives, you get fast disk performance without paying per-IOPS storage fees. Yes, self-hosting means you own updates, upgrades, and incident response instead of paying cloud markups. That becomes manageable once your stack handles automated backups, weekly restore drills, monitoring, and automatic failover with a standby database (`db02`). Supabase still makes sense if you specifically want its bundled Auth, Realtime, and Edge Functions for a frontend-only prototype.

As for skipping [Redis](https://redis.io/), [Elasticsearch](https://www.elastic.co/elasticsearch), and MySQL on day one, think past the first five minutes. Spinning up an extra network service is fast, but owning it means years of patching, monitoring, auth, timeouts, and recovery. Postgres already handles relational tables, durable background job queues, user sessions, and initial full-text search in one engine. Watch how state sneaks in, too. If Redis holds the only copy of a shopping cart, Redis just became a primary database you have to back up and recover. MySQL is a capable database, but matching the Stack's automatic failover and Postgres's write-ahead log (WAL) archiving - the continuous change log used for point-in-time backups - would mean extra moving parts to operate. Wait until real metrics show you have outgrown Postgres for heavy caching or search, then add a dedicated service (see [Monkeymaxxing Recipes](https://github.com/monkeymaxxing/monkeymaxxing-recipes)).

*Full comparisons: [Supabase](https://monkeymaxxing.com/compare/supabase/) and [Self-hosting cost breakdown](https://monkeymaxxing.com/guides/self-hosting-cost/).*

### Why `pg_auto_failover` with direct driver failover instead of Patroni + `etcd` or a database proxy?

Running [Patroni](https://patroni.readthedocs.io/) with Python and a 3-node [`etcd`](https://etcd.io/) cluster adds an entire distributed consensus system and several extra services to operate, just to decide which of two databases is primary. [`pg_auto_failover`](https://github.com/hapostgres/pg_auto_failover) ships as a standard Debian 13 package. It puts its tiny Postgres monitor right on your utility server (`util01`) and uses synchronous replication with quorum, meaning the primary waits for a healthy standby replica to confirm each write before reporting success to your app so acknowledged data survives a crash.

Instead of putting a database proxy or floating IP address in the middle, standard Postgres client drivers find the primary on their own. You list both database servers in one multi-host connection string, and the driver checks which server currently accepts writes. When a primary server loses power abruptly, open network connections can hang waiting for a reply that will never arrive. Tuned TCP keepalives on your app servers check idle connections regularly, so compatible drivers notice the dead primary and switch to the new one within about a minute. You do not need [PgBouncer](https://www.pgbouncer.org/) (a connection pooler) until database connections warn above 70% of Postgres's limit, or before adding another app server would push you past that limit.

Here is how `pg_auto_failover` behaves in practice, along with its real limits:

- **Measured failover times:** In measured tests, a planned switchover pauses writes for 2-6 seconds. On a sudden primary power loss, the replica promotes to primary in 24-30 seconds, app writes fail for 52-64 seconds while connections time out and reconnect, and the old primary rejoins automatically as a replica when it comes back online.
- **Staging stays isolated:** `staging01` runs plain Postgres without `pg_auto_failover`, so staging never holds a monitor password that could affect production.
- **Known limits:** Some framework URL parsers and database drivers need a small adjustment to handle multi-host primary detection. Also, if your sole replica is down for maintenance, the primary stops waiting for synchronous confirmation until the replica returns. And while `util01` is down, automatic failover pauses until `util01` is back online.

*More detail: [Automatic Postgres failover guide](https://monkeymaxxing.com/guides/automatic-postgres-failover/).*

### Why `pgBackRest`, Backblaze B2 Compliance Lock, weekly restore drills, and R2 + B2 for uploads instead of `pg_dump` or VPS snapshots?

Replication, backups, and restore drills protect you from three different disasters. Replication survives a dead server or disk, not an accidental `DELETE`. Journalspace learned that in 2008 when mirrored disks faithfully preserved an overwritten database with no backup to restore from. A nightly `pg_dump` (a plain SQL export) loses every write since the last dump and gets slow to restore once your database grows. Taking a live VPS disk snapshot while Postgres is actively writing can capture a half-written, corrupted database, and those snapshots sit inside the exact same VPS account an attacker could wipe - the mistake that destroyed Code Spaces in 2014.

The Stack handles each risk separately:

- **Continuous encrypted backups:** [`pgBackRest`](https://pgbackrest.org/) pairs full base backups with continuous write-ahead log (WAL) archiving - streaming every database change to off-site storage as it happens - targeting at most about a minute of lost writes. Backups are encrypted before they leave the server. You can restore the database to any chosen minute, or recover accidentally deleted rows into a separate copy without throwing away valid transactions written afterward.
- **Weekly automated restore drills:** Every week, an automated restore drill proves your backup credentials, decryption keys, and app check queries actually work. In the multi-server setup, your utility server (`util01`) spins up a throwaway `restore01` server for a few cents a week, tests the restore, and removes the server. In the 1-server setup, the drill runs locally using Debian's installed Postgres binaries at $0 extra cost.
- **Separate-company locked backups:** In the multi-server setup, backups go to [Backblaze B2](https://www.backblaze.com/cloud-storage) - a separate company from both your VPS provider and Cloudflare - with a 14-day Compliance Lock. Even though `pgBackRest` holds normal read, write, and delete permissions to manage retention, Compliance Lock protects every saved version for the full 14-day lock window. Not even the B2 account owner can shorten or remove it early. The 1-server setup keeps you to two accounts by using a locked [Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/) bucket instead, accepting that the Cloudflare account owner can remove R2 Bucket Lock - meaning an attacker who takes over your Cloudflare account could still unlock and delete those backups.
- **Nightly upload backups:** User uploads live in Cloudflare R2 outside your replaceable app servers. Because every app server holds the app's R2 write key, an app break-in or Cloudflare takeover could still wipe uploads. Each night, `util01` copies each bucket to B2 using [`rclone`](https://rclone.org/) (a cloud storage sync tool), with a read-only R2 token and a non-deleting B2 key that keeps 14 days of version history. Once an app has 100 or more files, the backup job alerts you if a nightly run would mark more than 10% of files as deleted, catching a mass-deletion bug or attack early while the old versions are still preserved.

This setup adds one extra B2 account in the multi-server layout, a few cents a week for `restore01`, and up to a 24-hour gap on upload backups so you are not paying for repeated full-bucket listing fees.

*More detail: [Proving Postgres backups guide](https://monkeymaxxing.com/guides/prove-postgres-backups/).*

## Monitoring and staging

### Why MMWatchdog and MMHotline (with an AI triage agent) instead of Prometheus/Grafana, Datadog, Monit, or PagerDuty?

Self-hosting [Prometheus](https://prometheus.io/), metric exporters, Alertmanager, and [Grafana](https://grafana.com/) means operating and tuning several extra services yourself. [Datadog](https://www.datadoghq.com/) and [PagerDuty](https://www.pagerduty.com/) skip that maintenance, then charge per server and per user as your fleet and team grow. Most small and medium teams do not need a monitoring stack that is harder to run than the app it watches.

[MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) is one small binary per server. It runs readable YAML checks, restarts crashed services locally (with a limit so a broken app does not loop forever), keeps local history with terminal charts, and watches for security updates. It also checks that scheduled jobs actually report in on time, so you find out when a backup job stops running without anyone noticing, and it reports to a fleet hub on your utility server (`util01`) that notices if any server stops checking in.

[MMHotline](https://github.com/monkeymaxxing/mmhotline) runs on `util01` and hands alerts to your own coding agent first - Claude, Codex, Gemini, or Grok - to investigate and optionally run pre-approved routine fixes. In recorded testing, a routine service fix finished in 55 seconds, with the alert clearing in about 2 minutes. Human handoffs took 60-110 seconds.

The safety net never trusts the AI blindly. If the triage agent cannot run, or an urgent alert stays unresolved after 3 minutes - 7 minutes during an active server replacement - MMHotline still wakes the human on call. A reassuring note from an agent cannot cancel an active outage. If `util01` itself dies, your app and database servers alert [Pushover](https://pushover.net/) directly after 2 minutes. A small outside monitor running on [Cloudflare Workers](https://workers.cloudflare.com/), completely separate from your servers, also wakes the on-call person after 5 minutes, with a backup alert after 10 minutes.

MMWatchdog and MMHotline are younger open-source tools than [Monit](https://mmonit.com/monit/) or PagerDuty. You will not get distributed tracing, centralized log search, cross-server Datadog or Grafana dashboards, or native PagerDuty multi-team routing and SMS. If your company eventually grows to the point where you genuinely need those, you can add them then.

*Full comparisons: [MMWatchdog vs. Datadog](https://monkeymaxxing.com/compare/mmwatchdog-vs-datadog/), [MMWatchdog vs. Monit](https://monkeymaxxing.com/compare/mmwatchdog-vs-monit/), [MMHotline vs. PagerDuty](https://monkeymaxxing.com/compare/mmhotline-vs-pagerduty/), [MMHotline vs. incident.io](https://monkeymaxxing.com/compare/mmhotline-vs-incident-io/), and [AI triage agent alerts guide](https://monkeymaxxing.com/guides/ai-triage-agent-alerts/).*

### Why optional `staging01` with seeded fake data instead of production dumps or PR preview environments?

Production customer data stays in production, along with your encrypted off-site backups and restore drills. It is never copied to laptops or staging, even after anonymizing. Laptops, staging servers, and AI coding chats are much easier to leak than a locked-down production database. Worse, any anonymizing script can miss a newly added column containing personal data without anyone noticing. Instead, apps keep a seed command with a size flag like `--orders 200000`, and CI runs that seed command against an empty Postgres database before every image build so your test-data script never breaks unnoticed as your schema changes.

`staging01` itself is optional. It is one small server running your app and plain Postgres, reachable only from `util01` and team key servers over [WireGuard](https://www.wireguard.com/) for SSH, with no production app secrets and no backups. Sharing one simple test environment lets a small team skip building and maintaining dynamic per-PR preview infrastructure, which cuts out a lot of unnecessary plumbing.
