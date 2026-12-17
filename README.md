<p><img src="docs/assets/logo.png" alt="" width="112"></p>

# The Monkeymaxxing Stack

**The complete agentic framework for running production systems - open source, batteries-included, built and run by your coding agent.**

The Monkeymaxxing Stack is like Rails or Django, for everything it takes to run production servers. Tools like Kubernetes only cover one narrow slice of the job and leave the rest on your plate. Here, your coding agent ([Claude](https://claude.com/claude-code), [Codex](https://openai.com/codex/), [Gemini](https://geminicli.com/), or [Grok](https://x.ai/)) builds and runs the whole system on your own [Debian](https://www.debian.org/) Linux servers - deploys, security, databases, backups, monitoring, alerts, and scaling - using 40+ tested operating guides, with no hosted platform in the middle.

It uses the classic server architecture that has run billion-dollar companies for decades. One simple design takes you from a single server (from ~$6/mo) to thousands of bare-metal machines without ever outgrowing it, at 10-40x lower bills than hosting platforms like [Heroku](https://www.heroku.com/), [Render](https://render.com/), or [Railway](https://railway.com/) and big cloud, with no compute-provider lock-in. Start fresh with the whole Stack, or pull standalone tools and patterns into systems you already run.

> [!NOTE]
> **This is an alpha release.** The server setup underneath is boring, battle-tested Linux and Postgres, while the automation around it is new and still changing. We run it on our own servers, but expect rough edges. Try it on a side project or test server before moving critical production, and if anything confuses you or breaks, [let us know](CONTRIBUTING.md).

## Why use a server systems framework when you already have a coding agent?

Claude or Codex can put your app on a server in an afternoon, so it's fair to ask why you need a framework at all. Still, you wouldn't ask a coding agent to invent a web framework from scratch for every project. You use Rails, Django, or Laravel because decades of security fixes, conventions, and hard lessons are already built in and tested.

Server ops is no different. Left to itself, an agent tends to copy Big Tech complexity while skipping the safeguards that keep a company alive. The Stack puts **25+ years of production experience, 300+ startup reviews, and 40+ tested operating guides** into readable config and guide files tracked in Git that your coding agent can read, explain, and run - so it starts from proven decisions instead of inventing an untested setup from scratch.

| An unguided coding agent | With the Monkeymaxxing Stack |
| --- | --- |
| Defaults to Big Tech bloat: premature Kubernetes, Terraform sprawl, and a dozen pricey cloud services | Gives your agent a first-principles layout with only the pieces you need and [documented reasons for every choice](docs/architecture-faq.md) |
| Builds for imaginary scale while skipping locked backups, restore drills, and outside alarms | Wires in locked offsite backups, weekly restore drills, closed ports, and an outside alarm from day one (plus your 3 a.m. triage agent on multi-server setups) |
| Sticks you with steep cloud markups and monthly SaaS bills for monitoring, logs, and alerts | Runs at raw server prices with no compute-provider lock-in, and eliminates 10+ monthly SaaS bills and accounts |
| Leaves a tangled setup that future agents struggle to read or change safely | Keeps the whole system in readable files tracked in Git that any coding agent understands in minutes |

## Ten production jobs, already wired together

Every row below is a job a growing company normally has to research, pay for, wire up, and maintain.

| The job | Without the Stack | With the Stack |
| --- | --- | --- |
| **Setting up and changing servers** | Write and maintain fragile scripts or complex config tools yourself | Repeatable server configuration management via `MMX`: roll out changes across every server, audit for drift, or rebuild any box from scratch |
| **Zero-downtime deploys and scaling** | Pay steep hosting-platform markups, or babysit a Kubernetes cluster | Health-checked deploys with instant rollback and optional load-based autoscaling |
| **Keeping your database up if a server dies** | Pay steep cloud markups for managed Postgres, or wire up failover yourself | Optional spare Postgres server (`db02`) takes over automatically if the main one fails |
| **Backups you know actually restore** | Hope untested backups still work, or build restore drills yourself | Continuous Postgres WAL archiving to locked offsite storage, verified automatically by a weekly restore drill |
| **Watching every server and website** | Pay another monthly bill for Datadog, Pingdom, or UptimeRobot | Built-in server, service, and website monitoring (`MMWatchdog`) |
| **Waking the right person on call** | Pay per-seat bills to PagerDuty or incident.io every month | Built-in on-call schedules and phone alerts at $0 per seat (`MMHotline`, multi-server setup) |
| **Handling 3 a.m. alerts** | Get woken up at 3 a.m. for every alert, or build your own triage bot | Your separate triage agent investigates and runs pre-approved fixes before waking anyone (multi-server setup) |
| **Status page and outside alarm** | Two more monthly subscriptions to manage (Statuspage, Healthchecks.io) | Outside alarm runs free in your Cloudflare account (both setups), and the offsite status page runs in Cloudflare R2 (multi-server setup), keeping alerts working during a full hosting-provider outage |
| **Locking down access and secrets** | Wrestle with firewalls, laptop VPNs, and server keys scattered on laptops | Closed web ports (Cloudflare Tunnel) and closed SSH ports (`doubleshell`), plus encrypted WireGuard mesh and production keys kept off laptops on a 2FA-locked key server (multi-server setup) |
| **Security updates and emergency guides** | Patch Linux by hand and scramble during outages or break-ins | Automatic security patches, urgent exploit alerts, and 40+ step-by-step operating guides |
| **Bottom line** | **Months of decisions, hundreds of engineering hours, and 10+ separate paid accounts** | **One Git repository your coding agent builds and runs (4 open-source tools, 40+ operating guides, $0 license or seat fees)** |

## The Monkeymaxxing tools

The Stack combines four focused, open-source tools with plain Debian Linux, Postgres, Caddy, WireGuard, and SSH:

| Tool | What it does |
| --- | --- |
| [MMX](https://github.com/monkeymaxxing/mmx) | Sets up your servers from your systems repository, audits for drift, and applies every later change |
| [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) | Watches your servers, services, and websites, restarts failed services, and sends alerts |
| [MMHotline](https://github.com/monkeymaxxing/mmhotline) | Routes urgent alerts by on-call schedule, lets a triage agent investigate first, and sends a quiet periodic system summary ($0/seat, multi-server setup) |
| [doubleshell](https://github.com/monkeymaxxing/doubleshell) | Runs a per-session userspace WireGuard tunnel via SSH `ProxyCommand`, so you can close port 22 to the internet without a laptop VPN |
| **Monkeymaxxing Stack** (this repository) | The coding-agent skill, system templates, setup helpers, and 40+ operating guides that wire these tools together |

Each tool also works on its own. You do not need to learn them before starting: your coding agent installs the pinned releases and runs them for you. To see working apps built for the Stack, browse the [app framework examples](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/frameworks/README.md) in [Monkeymaxxing Recipes](https://github.com/monkeymaxxing/monkeymaxxing-recipes).

## One simple design, from one server to thousands

Learn one simple server pattern once, and scale it without ever outgrowing it as real load or business stakes grow:

| Stage | Typical cost | What runs |
| --- | --- | --- |
| **1 server** | from ~$6/mo | App and Postgres share `server01`, with locked Cloudflare R2 backups, weekly restore drills, closed ports, and a Cloudflare outside alarm |
| **4 servers (multi-server base)** | from ~$24/mo | Dedicated `app001`, `db01`, `util01` (monitoring hub, MMHotline, your 3 a.m. triage agent), and `key01` (2FA-locked key server so production keys stay off laptops), plus Backblaze B2 Compliance Lock backups |
| **5-6 servers (failover)** | from ~$30-$36/mo | Adds standby Postgres `db02` for automatic database failover (5 servers, from ~$30/mo) and a second app server `app002` for zero-downtime app failover (6 servers, from ~$36/mo) |
| **20+ app servers** | Raw VPS prices | Your agent adds dedicated load balancers (`lb01`, `lb02`), enables connection pooling, and adds read replicas and dedicated job workers |
| **100s-1,000+ servers** | Raw bare metal | Same pattern on raw bare-metal hardware at list price, with no cluster control plane to babysit |

### Two starting setups, same app contract

Both starting setups share the same app contract (Postgres, a `Containerfile`, a health URL such as `/up` or `/health`, `PORT`, `WEB_CONCURRENCY`, separate migrate, web, and optional jobs commands, and Cloudflare R2 if the app handles uploads). Moving from 1 server to multiple servers needs no app rewrite.

Your coding agent recommends a starting setup based on **what is at stake**, not how many people are on your team:

| Setup | Servers & typical cost | Accounts | When it fits | Honest limits |
| --- | --- | --- | --- | --- |
| **1-server setup** | 1 Debian 13 server (`server01`, from ~$6/mo) | 2 infrastructure accounts: any VPS provider + Cloudflare (Free + R2) (plus GitHub for your repos) | Side projects, prototypes, and early launches where one person administers the server and a rebuild outage is acceptable | If `server01` dies, the site is down until you notice and rebuild from Git and R2 backups (about 30 minutes of rebuild time). Encrypted vault and keys stay on your laptop (kept out of AI chat, no separate key server). The Cloudflare account owner can remove R2 Bucket Lock. Alerts go straight to you with no triage agent. |
| **Multi-server setup** | 4 servers base (from ~$24/mo: `app001`, `db01`, `util01`, `key01`); 5 servers (from ~$30/mo) with spare Postgres `db02` for automatic failover; 6 servers (from ~$36/mo) with a second app server `app002`; +1 key server (from ~$6/mo) per extra teammate | 3 infrastructure accounts: VPS provider + Cloudflare + Backblaze B2 (plus GitHub for your repos) | Paying customers, data you cannot afford to lose, more than one person needing server access, stolen-laptop protection, or 3 a.m. alert triage | The 4-server base has one app server and one database server; add `db02` for automatic Postgres failover and `app002` for zero-downtime app failover. |

Both setups are tested starting defaults, and your Stack configuration lives as plain files in your own Git repository. If you start on the 1-server setup and later want a multi-server feature that fits on the same server (such as Backblaze B2 backups with Compliance Lock, an offsite status page, or MMHotline), ask your coding agent to add it. Features that require extra servers - such as a staging environment, a separate key server, or automatic database failover (which needs both a standby database and a third monitor server) - mean adding those servers. Once you want several multi-server features together, moving to the full multi-server setup is usually simpler because it is tested end to end as one system.

### 1-server setup (about $6/mo)

```text
          your users
              |
          Cloudflare (Free + R2 locked backups + outside alarm Worker)
              |
          server01 (Debian 13: Caddy + your app containers + Postgres 17 + MMWatchdog)
              ^
   your laptop (doubleshell over WireGuard + MMX + encrypted secrets vault)
```

One server (`server01`) runs Caddy, your app's web and background-job containers, Postgres 17 with continuous `pgBackRest` WAL archiving to a locked Cloudflare R2 bucket, a weekly local restore drill in a throwaway Postgres instance, and `MMWatchdog`. A free Cloudflare Worker acts as an outside alarm: `server01` checks in to it every minute (dead-man's switch), and the Worker probes your public `/health` URL from Cloudflare's edge every 5 minutes. You can run multiple apps on one `server01`.

### Multi-server setup (4+ servers, from about $24/mo)

```text
              your users
                  |
              Cloudflare (Free + R2 uploads + Access for private dashboards)
                  |
   app servers        app001, app002, ...
                  |
   database servers   db01, db02, ...  --> Backblaze B2 (Compliance Lock backups)

   utility server     util01: MMX, MMWatchdog hub, MMHotline + triage agent, main Git repo
   key servers        key01, key02, ...: 2FA-locked key boxes (no production keys on laptops)
```

Each server role is a **pool** that scales independently. The base multi-server setup runs 4 servers (`app001`, `db01`, `util01`, and `key01`). Add `db02` (5 servers, about $30/mo) for automatic Postgres failover, `app002` (6 servers, about $36/mo) for zero-downtime app failover, `staging01` for pre-production testing, or extra key servers (about $6/mo each) for teammates. The same pool shape scales to dozens or thousands of servers.

### Moving from 1 server to multiple servers

When an app on the 1-server setup grows into paying customers, teammates, or failover needs, tell your coding agent *"Move us to the multi-server setup."* The Stack builds the multi-server setup beside `server01` in a new systems repository, reuses your existing R2 uploads bucket, checks your Postgres driver for multi-host failover, moves the app and Postgres data with a short write pause, and retires `server01` only after everything is verified.

## Security, backups, and 3 a.m. alerts

### Security: locked down from day one

- **Zero open web or SSH ports:** All web traffic enters through a post-quantum Cloudflare Tunnel that filters attackers before requests reach your servers. `doubleshell` runs a per-session userspace WireGuard tunnel via SSH `ProxyCommand` with a preshared key and no laptop VPN, so port 22 stays closed to the internet.
- **No production keys on laptops (multi-server setup):** SSH keys, cloud provider tokens, and database secrets stay on a dedicated key server (`key01`) behind a 6-digit phone authenticator code. Your coding agent opens a time-limited, 2FA-approved SSH session to `key01`, which signs SSH connections and injects provider tokens without exposing raw keys - so a stolen laptop or a poisoned npm/pip package cannot copy production keys out. Each extra teammate gets their own $6/mo key server so you can revoke access per person. (In the 1-server setup, keys stay in a password-encrypted `age` vault on your laptop, which keeps setup to 1 server and 2 infrastructure accounts with the trade-off that a compromised laptop can reach `server01`.)
- **Private encrypted network and automatic patching:** WireGuard encrypts all server-to-server traffic, Debian security updates install automatically, urgent exploit alerts reach you immediately, and a one-command operating guide locks out a breach.
- **Use only a coding agent you trust:** Your agent configures and runs your servers; if you would not trust an agent with that access, do not use it here. Secrets stay out of AI chat in both setups (entered at local hidden prompts or generated directly into the encrypted vault), and every planned change runs through Git review and dry runs before going live.

### Backups you know actually restore

- **Automatic weekly restore drills:** Every week, the Stack restores your latest backup into a throwaway Postgres instance and runs your app's verification queries - so you never find out your backups are broken during an emergency.
- **Locked against deletion:** Offsite backups are locked for 14 days by default so a compromised server cannot wipe them (Backblaze B2 Compliance Lock in the multi-server setup, which even the account owner cannot delete early; Cloudflare R2 Bucket Lock in the 1-server setup). Multi-server setups also copy user uploads nightly from R2 to Backblaze B2.
- **Restore to any minute:** `pgBackRest` streams every Postgres write continuously to offsite storage, letting you recover to the exact minute before a bad migration or mistake.

### 3 AM alerts and full provider outages

On 1 server, alerts go straight to you. In the multi-server setup, **your separate triage agent** on `util01` takes the first shift:

1. **03:02 - `MMWatchdog` spots a failure:** Your app stops answering health checks and fires an alert to `MMHotline`.
2. **03:03 - Triage agent investigates:** Running on `util01`, the triage agent reads logs and runs pre-approved fixes within limits you set.
3. **03:05 - Fixed, or escalated:** If health checks pass, nobody wakes up. If the fix fails or takes too long, `MMHotline` wakes whoever is on call.

**What if your entire hosting provider goes down?** A full provider outage takes your app, database, and triage agent offline together. Because the **outside alarm** and offsite status page run in your separate Cloudflare account, the outside alarm still rings your phone and your status page stays online in Cloudflare R2 (ready for you to post an update) even if your whole hosting provider disappears.

## What about Kubernetes?

Teams often reach for [Kubernetes](https://kubernetes.io/) years before they need it. Its own documentation under ["What Kubernetes is not"](https://kubernetes.io/docs/concepts/overview/) explains that Kubernetes operates at the container level and leaves databases, backups, monitoring, alerting, host OS maintenance, and SSH access to you.

| The job | The Monkeymaxxing Stack | Kubernetes |
| --- | --- | --- |
| Release your app without downtime | Health-checked deploys with instant rollback | Yes |
| Grow when load grows | Autoscaling app servers within limits you set | Yes |
| Set up and change your servers | `MMX` (Git-tracked configuration management) | Not its job |
| Database that survives a server failure | Optional spare Postgres server with automatic failover | Not its job |
| Locked backups, proven to restore | 14-day locked offsite backups and weekly restore drill | Not its job |
| Watch every server and service | `MMWatchdog` | Not its job |
| On-call schedules and 3 AM alert triage | `MMHotline` and the triage agent | Not its job |
| Offsite status page and outside alarm | Both run free in Cloudflare, even during a hosting outage | Not its job |
| Lock down access and secrets | Closed web ports (Cloudflare Tunnel), closed SSH ports (`doubleshell`), and keys off laptops (multi-server setup) | Not its job |
| Security patches and break-in response | Automatic patching, exploit alerts, and emergency lockout | Not its job |

> "I think Kubernetes is overused, because people just don't quite understand what it does."
> - **Kelsey Hightower**, co-author of *Kubernetes: Up and Running*

If your app runs on Kubernetes now, see [Move from Kubernetes](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/migrations/from-kubernetes.md).

## What it costs

Hosting platforms and big clouds bill per service, per seat, and per gigabyte. With the Stack, you pay raw VPS or bare-metal providers directly at list price, with $0 license or seat fees.

### Raw servers vs. hosting platforms and big cloud

**Starting small (2 vCPU, 4 GB RAM, per month):**

| Provider | Monthly price | Compared to your VPS |
| --- | --- | --- |
| **Your VPS (OVHcloud US or Hetzner Cloud)** | **about $6** | **1x** |
| [Fly.io](https://fly.io/) | $66 | 11x |
| [Railway](https://railway.com/) | $80 | 13x |
| [Render](https://render.com/) | $85 | 14x |
| [Heroku](https://www.heroku.com/) | $150 | 25x |

Even the 4-server multi-server setup (about $24/mo) costs less than a single small box on any hosting platform above.

**Serious production power (16 threads, 64 GB RAM, 512 GB fast NVMe SSD, per month):**

| Provider | Monthly price | Compared to bare metal |
| --- | --- | --- |
| **Bare metal (Hetzner AX42)** | **about $91** | **1x** |
| GCP | about $640 | 7x |
| AWS EC2 | about $695 | 7.6x |
| Railway | about $960 | 11x |
| AWS RDS Postgres | about $1,145 | 13x |
| Heroku | about $1,280 | 14x |

**Heavy database disk speed (50,000 IOPS on 16 threads, 64 GB RAM, 512 GB storage):**

| Provider | Monthly price | Annual price | Compared to bare metal |
| --- | --- | --- | --- |
| **Your bare metal (local NVMe, 50k-100k+ IOPS included)** | **about $91/mo** | **about $1,090/yr** | **1x** |
| AWS EC2 + paid fast storage (`io2`, $2,908/mo for disk speed alone) | about $3,560/mo | about $42,700/yr | about 39x |

(Catalog prices read November 2026; bandwidth on AWS and hosting platforms adds another $50-$150/TB. See [platform migration guides](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/migrations/README.md) for Heroku, Railway, Replit, Vercel, Render, Fly.io, Kubernetes, and more.)

These tables compare raw server and disk list prices against on-demand hosting-platform and cloud list prices (not reserved or committed-use discounts). Managed platforms bundle convenience, vendor support, and compliance inheritance, and self-hosting still involves your coding agent and occasional oversight. If your current hosting bill is $50/mo and you never want to think about servers or Postgres, staying on a managed platform can easily be the right call.

### Exact Stack setup costs

You pay your chosen providers directly at their own list prices (Hetzner Cloud Europe read 2026-11-15, ex-VAT; OVHcloud US VPS read 2026-11-17, month to month):

| Setup | Servers (2 vCPU, 4 GB each) | Hetzner Cloud (Europe) | OVHcloud VPS (US) |
| --- | --- | --- | --- |
| **1-server setup** | `server01` (1 server) | EUR 5.99/mo | $5.85/mo |
| **Multi-server base** | `app001`, `db01`, `util01`, `key01` (4 servers) | EUR 23.96/mo | $23.40/mo |
| **Multi-server + DB failover** | + `db02` (5 servers) | EUR 29.95/mo | $29.25/mo |
| **Multi-server + DB & app failover** | + `db02`, `app002` (6 servers) | EUR 35.94/mo | $35.10/mo |
| **Each extra teammate** | + 1 key server (`key02`, ...) | +EUR 5.99/mo | +$5.85/mo |

Other provider costs you still pay directly:

- **Cloudflare:** Free plan is $0. R2 storage is free up to 10 GB/mo, then $0.015/GB/mo. Cloudflare Workers Free covers the outside alarm in both setups.
- **Backblaze B2 (multi-server only):** First 10 GB free, then $6/TB/mo (about $0.006/GB/mo).
- **Alerts:** Pushover is $4.99 once per person/platform after a 30-day free trial; Slack, Discord, Telegram, webhooks, and email are also supported.
- **Weekly restore drill (multi-server):** One temporary server for a few minutes once a week (a few cents per run).
- **Coding agent:** Your existing Claude, Codex, Gemini, or Grok subscription or API access (plus API usage when the multi-server triage agent investigates an alert).

## It's your system - change whatever you like

**Nothing phones home - Monkeymaxxing could disappear tomorrow and your servers wouldn't blink.** Everything is open source under Apache 2.0, runs in your own accounts on any Linux VPS or bare-metal provider, and lives as readable files in your own Git repository.

- **The Stack is meant to be forked and owned:** the templates, playbooks, and operating guides are copied whole into your own Git repository, so once set up they become your team's own system to customize however you want.
- **The four Go tools are meant to be extended and easy to maintain:** `MMX`, `MMWatchdog`, `MMHotline`, and `doubleshell` are modeled on mature tools, support custom modules, checks, alert destinations, schedules, and webhooks, and are kept deliberately small with minimal dependencies so your coding agent can audit, patch, or adapt them if you ever need to.
- **Automated security hygiene:** every Monkeymaxxing repository runs CI-gated releases (nothing publishes unless every test passes), and each Go tool runs an automated weekly vulnerability check on its dependencies and Go toolchain.

Because your whole system is plain text in Git, customizing it is just asking your coding agent:

- *"Add a Redis cache for my app."*
- *"Watch our job queue and alert us if more than 500 jobs back up."*
- *"Send alerts to our internal ticket system too."*
- *"Set up an on-call schedule where Dana covers weekends and holidays."*
- *"Switch my backups to Backblaze B2 with a compliance lock."*

Every planned change is a Git commit you review before it goes live, and you can ask your agent to audit live servers against Git anytime so nothing drifts. Browse [Monkeymaxxing Recipes](https://github.com/monkeymaxxing/monkeymaxxing-recipes) for ready-made app framework guides (Rails, Django, FastAPI, Laravel, Express, Next.js, Go, Rust, and more), migration guides for nearly 20 platforms, extra server providers, and add-ons.

## When the full Stack might not fit

You never have to adopt the entire Stack. Each Go tool works on its own, the locked-backup and weekly restore-drill patterns can be borrowed into any existing setup, and the Stack itself is meant to be forked if you want to swap Postgres, Debian, or Cloudflare for something else.

That said, the **default full Stack** is probably not the best fit if:

- **You need managed-cloud compliance inheritance or vendor SLAs** (such as SOC 2, HIPAA, or PCI attestations handled by a cloud vendor).
- **You want a hosting vendor to own operations completely**, rather than working with a coding agent to run and troubleshoot your own Linux and Postgres servers.
- **Your traffic cannot sit behind Cloudflare** (Cloudflare is the default Stack's one intentional front-door dependency, chosen so your servers never expose public web ports; the trade-off is that Cloudflare handles ingress) or your app does not fit the default Postgres and container contract and you do not want to fork the templates.
- **You want to adopt an existing fleet in place** rather than setting up fresh Debian 13 servers.
- **You are running mission-critical production today and require `v1.0+` maturity** and broad community history before adopting new tooling.

## What the setup is like

### 1-server setup (under 1 hour once your domain is on Cloudflare, about 10-15 minutes of your time)

| Part | Your time | What you do | What your agent does |
| --- | --- | --- | --- |
| **1. Your app** | about 5 min | Approve app changes once | Checks app requirements and adds CI workflow if needed |
| **2. Your server and Cloudflare** | about 5-10 min | Create one Debian 13 VPS, paste its IP, enter vault passphrase and Cloudflare key at hidden local prompts | Sets up WireGuard/doubleshell, Cloudflare tunnel, DNS, locked R2 bucket, and outside alarm Worker |
| **3. Install and go live** | 0 min | Nothing | Configures `server01`, backs up Postgres, verifies restore drill, and brings your site live |
| **4. Alerts** | about 5 min | Enter alert keys (Pushover, Slack, Discord, Telegram, webhook, or email) and confirm a test alert | Configures `MMWatchdog` and tests both local alerts and the outside alarm |

### Multi-server setup (as fast as 2 hours, about 30-35 minutes of your time)

| Part | Total time | Your time | What you do | What your agent does |
| --- | --- | --- | --- | --- |
| **1. Your app** | about 5 min | about 2 min | Approve app changes once | Gets your app ready to deploy |
| **2. Your accounts** | about 25 min | about 20 min | Create missing accounts (VPS, Cloudflare, Backblaze B2, GitHub), supply keys via hidden prompts, approve real monthly prices | Checks keys, builds your key server (`key01`), orders servers, configures accounts |
| **3. Your keys locked away** | about 5 min | about 5 min | Save console password and recovery passphrase, scan one 2FA phone code | Locks your key server (`key01`) |
| **4. Your servers** | about 40 min | 0 min | Nothing (laptop can sleep) | Installs everything on `app001`, `db01`, `util01`, runs backups, proves a restore drill |
| **5. Live** | about 15 min | 0 min | Nothing | Verifies your live site and runs the first release |

Phone alerts follow in about 15 minutes (about 5 minutes of your time). The triage agent, offsite status page, and written operating handover follow whenever you want them.

You control the pace: say `"guide me"` anytime to slow down and hear why each part exists before it runs, or `"go fast"` to let the agent move quickly and stop only when it needs you.

## Give it to your coding agent

### Plan first (read-only - changes nothing yet)

Paste this prompt into Claude, Codex, Gemini, or Grok inside your app's folder:

> Read the Monkeymaxxing Stack at https://github.com/monkeymaxxing/monkeymaxxing-stack, then inspect this app. Don't install or change anything. Before recommending a setup, ask me anything you can't tell from the code: Does this app have paying customers or data I can't afford to lose? Does anyone besides me need server access? Would a few hours of downtime while rebuilding a server be OK? Based on my answers and the app, recommend either the 1-server setup or the multi-server setup (with exact server count, monthly provider cost, required accounts, app changes, and failure limits). If I tell you what I pay for hosting now, compare the two.

### Install the skill

The short way: tell your coding agent *"Install the Monkeymaxxing Stack skill from github.com/monkeymaxxing/monkeymaxxing-stack at its newest release."* Then start a new session in your app's folder and say *"Set up the Monkeymaxxing Stack for my app."*

By hand, clone the repository, check out the newest release tag, and copy `skills/monkeymaxxing-stack` into your agent's skills directory:

```sh
git clone https://github.com/monkeymaxxing/monkeymaxxing-stack.git ~/monkeymaxxing-stack
git -C ~/monkeymaxxing-stack checkout "$(git -C ~/monkeymaxxing-stack describe --tags --abbrev=0)"

# Claude Code (~/.claude/skills)
mkdir -p ~/.claude/skills
cp -R ~/monkeymaxxing-stack/skills/monkeymaxxing-stack ~/.claude/skills/

# Codex (~/.agents/skills)
mkdir -p ~/.agents/skills
cp -R ~/monkeymaxxing-stack/skills/monkeymaxxing-stack ~/.agents/skills/

# Gemini CLI (~/.gemini/skills)
mkdir -p ~/.gemini/skills
cp -R ~/monkeymaxxing-stack/skills/monkeymaxxing-stack ~/.gemini/skills/

# Grok CLI (~/.grok/skills)
mkdir -p ~/.grok/skills
cp -R ~/monkeymaxxing-stack/skills/monkeymaxxing-stack ~/.grok/skills/
```

Copy the directory rather than symlinking it so coding agents in auto mode can read the skill without prompting on every file. Always use a tagged release (such as `v0.2.1`), not `main`: released tags pin verified software archives.

When GitHub is unavailable, clone from the GitLab mirror at [gitlab.com/monkeymaxxing/monkeymaxxing-stack](https://gitlab.com/monkeymaxxing/monkeymaxxing-stack).

To upgrade the skill later, fetch tags, check out the new release tag, and replace the copied skill directory. Your running servers never change until you ask your agent to run the upgrade operating guide ([multi-server](skills/monkeymaxxing-stack/systems_repository_template/operating_guides/upgrade_to_a_new_stack_version.md) or [1-server](skills/monkeymaxxing-stack/one_server/systems_repository_template/operating_guides/upgrade_to_a_new_stack_version.md)).

## Documentation

| Read | When you want to know |
| --- | --- |
| [Skill router (`SKILL.md`)](skills/monkeymaxxing-stack/SKILL.md) | How your coding agent picks the right setup and routes day-2 work |
| [1-server setup guide](skills/monkeymaxxing-stack/one_server/GUIDE.md) | Full agent instructions and template for the 1-server setup |
| [Multi-server setup guide](skills/monkeymaxxing-stack/multi_server_guide.md) | Full agent instructions and template for the multi-server setup |
| [Moving from 1 server to multiple servers](skills/monkeymaxxing-stack/systems_repository_template/operating_guides/move_from_one_server.md) | How the parallel-build move works with no app rewrite |
| [A running Stack system, day to day](docs/day-to-day-operation.md) | What happens on failures, deploys, alerts, and growth |
| [Multi-server operating guides](skills/monkeymaxxing-stack/systems_repository_template/operating_guides) | Tested steps for every multi-server day-2 job |
| [1-server operating guides](skills/monkeymaxxing-stack/one_server/systems_repository_template/operating_guides) | Tested steps for every 1-server day-2 job |
| [App framework examples](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/frameworks/README.md) (Monkeymaxxing Recipes) | Working examples in Rails, Django, Laravel, Next.js, Go, Rust, and more |
| [Platform migration guides](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/migrations/README.md) (Monkeymaxxing Recipes) | Moving from Heroku, Render, Railway, Fly.io, Vercel, Kubernetes, and more |
| [Why the Stack is built this way](docs/architecture-faq.md) | How the Stack scales up, and short answers with real numbers behind every architectural choice |
| [The design](docs/design.md) | Reasons behind every architectural choice in both setups |

## Why the name, and who built this

"Monkeymaxxing" means rejecting the galaxy brain and returning to monkey. Instead of too many services, too many tools, and parts nobody on the team fully understands, you run simple, obvious systems that one person can understand and fix fast. Keep your servers boring and cheap so your time and creativity go into product and distribution.

The Stack was created by Matt Jaynes after 25+ years running production systems, 300+ startup reviews, and dozens of production rescues. He is also the author of *Taste Test: Puppet, Chef, SaltStack, Ansible*. Learn more at [monkeymaxxing.com](https://monkeymaxxing.com/).

## New releases and security fixes

To hear about new releases, security fixes, and videos, sign up for [Monkeymaxxing updates by email](https://monkeymaxxing.com/updates/).

## Contributing

Report a bug (through your coding agent, the feedback form, or GitHub) or propose a change as [CONTRIBUTING.md](CONTRIBUTING.md) describes. [AGENTS.md](AGENTS.md) is the starting point for working on this repository. [docs/acceptance.md](docs/acceptance.md) lists required outcomes, [docs/design.md](docs/design.md) records design reasons, and [docs/testing.md](docs/testing.md) explains how to test changes.

## License

Apache License 2.0. Included dependencies keep their own licenses.
