<p><img src="docs/assets/logo.png" alt="" width="112"></p>

# The Monkeymaxxing Stack

**Simple, quiet production infrastructure your coding agent builds and runs in your own accounts - from one $6/mo server to thousands.**

The Monkeymaxxing Stack is an open-source production system for web apps, websites, and APIs. Your coding agent - [Claude](https://claude.com/claude-code), [Codex](https://openai.com/codex/), [Gemini](https://geminicli.com/), or [Grok](https://x.ai/) - inspects your app, recommends the right starting setup for what is at stake, builds it in your own accounts on plain Debian Linux servers, and runs day-to-day operations through tested operating guides.

Everything runs on commodity VPS or bare-metal servers you own, with compute 7-40x cheaper than hosting platforms (such as Heroku, Render, or Railway) and big cloud.

> [!NOTE]
> **This is an alpha version.** The system's design is solid. The setup may still have a few rough spots, but your coding agent can get you past them. If anything confuses you or breaks, tell your coding agent *"Report this to the Monkeymaxxing team"* (it shows you the exact scrubbed text before sending) or see [how to report it](CONTRIBUTING.md). Thanks!

## One system, two starting setups

Both starting setups share the same app requirements (Postgres, Cloudflare R2 for uploads, a `Containerfile`, `/health`, `PORT`, `WEB_CONCURRENCY`, and separate migrate, web, and jobs commands). Moving from 1 server to multiple servers needs no app rewrite.

Your coding agent recommends a setup based on **what is at stake**, not how many people are on your team:

| Setup | Servers & typical cost | Accounts | When it fits | Honest limits |
| --- | --- | --- | --- | --- |
| **1-server setup** | 1 Debian 13 server (`server01`, ~$6/mo) | 2: any VPS provider + Cloudflare (Free + R2) | Side projects, prototypes, and early launches where one person administers the server and a rebuild outage is acceptable | If `server01` dies, the site is down until rebuilt from Git and R2 backups (~30 minutes). Encrypted vault and keys stay on your laptop (kept out of AI chat, no separate key server). The Cloudflare account owner can remove R2 Bucket Lock. Alerts go straight to you with no triage agent. |
| **Multi-server setup** | 4 servers base (~$24/mo: `app001`, `db01`, `util01`, `key01`); 5 servers (~$30/mo) with spare Postgres `db02` for automatic failover; 6 servers (~$36/mo) with a second app server `app002`; +1 key server (~$6/mo) per extra teammate | 3: VPS provider + Cloudflare + Backblaze B2 | Paying customers, data you cannot afford to lose, more than one person needing server access, stolen-laptop protection, or 3 AM alert triage | The 4-server base has one app server and one database server; add `db02` for automatic Postgres failover and `app002` for zero-downtime app failover. |

Both setups are tested starting defaults, and your Stack configuration lives as plain files in your own Git repository. If you start on the 1-server setup and later want a multi-server feature that fits on the same server (such as Backblaze B2 backups with Compliance Lock, an offsite status page, or MMHotline), ask your coding agent to add it. Features that require extra servers - such as a staging environment, a separate key server, or automatic database failover (which needs both a standby database and a third monitor server) - mean adding those servers. Once you want several multi-server features together, moving to the full multi-server setup is usually simpler because it is tested end to end as one system.

## What you get

- Built and run by your coding agent (tested end-to-end on Claude, Codex, Gemini, and Grok)
- Plain Debian Linux, Postgres, Caddy, WireGuard, and SSH
- Opinionated defaults with documented reasons for every choice

**Cost and portability**

- Compute 7-40x cheaper than hosting platforms (Heroku, Railway, Render, Replit) and big cloud (especially bare-metal NVMe IOPS)
- Fully open source (Apache 2.0)
- 1-server setup goes live in under an hour (~10-15 minutes of your time); multi-server setup goes live in as fast as 2 hours (~30-35 minutes of your time)
- Migration guides for nearly 20 platforms (Heroku, Railway, Replit, Vercel, Render, Fly.io, Kubernetes, and more)
- Working example apps for major frameworks (Rails, Django, FastAPI, Laravel, Express, Next.js, Go, Rust, and more)
- Runs on any Linux VPS or bare-metal provider; switch providers anytime from Git and backups

**Deploys and scaling**

- Zero-downtime, health-checked deploys with instant rollback
- Every server change is a Git commit applied by MMX (full audit trail, rebuildable from scratch)
- Tested operating guides for common day-2 jobs (add a server, replace a failed server, lost laptop, point-in-time database restore, move from 1 server to multiple servers)
- Automatic app-server scaling within limits you set (multi-server setup)
- Automatic Postgres failover once you add `db02` (multi-server setup)
- Scales from 1 server to thousands without a container orchestrator

**Security**

- Zero open web ports (all traffic enters through post-quantum Cloudflare Tunnel)
- Zero open SSH ports (`doubleshell` carries SSH over WireGuard with a preshared key, no laptop VPN)
- Secrets stay out of AI chat in both setups (entered at local hidden prompts or generated directly into an encrypted `age` vault)
- Multi-server setup adds a locked **key server** (`key01`, 2FA phone-code login, no production keys on laptops), encrypted server-to-server WireGuard mesh, and an emergency break-in lock-out button

**Alerting**

- Built-in monitoring and alerting on every server (`MMWatchdog`)
- Outside alarm in Cloudflare that wakes you even if your server goes completely offline
- Multi-server setup adds `MMHotline` (on-call schedules, an AI triage agent that investigates before waking you, and an offsite status page)

**Backups**

- Continuous Postgres WAL archiving and nightly backups (point-in-time recovery to any minute)
- Locked backups that a compromised server cannot delete (R2 Bucket Lock on 1-server; Backblaze B2 Compliance Lock on multi-server, which even the account owner cannot delete early)
- Automated weekly restore drill that actually restores your latest backup and runs your verification queries
- Multi-server setup also copies user uploads nightly from R2 to Backblaze B2

Your team owns every account, every server, and all the data.

To see working apps built for the Stack, browse the
[app framework examples](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/frameworks/README.md) in
[Monkeymaxxing Recipes](https://github.com/monkeymaxxing/monkeymaxxing-recipes).

## The Monkeymaxxing tools

The Stack combines four focused, open-source tools:

| Tool | What it does |
| --- | --- |
| [MMX](https://github.com/monkeymaxxing/mmx) | Sets up your servers from your systems repository and applies every later change |
| [MMWatchdog](https://github.com/monkeymaxxing/mmwatchdog) | Watches your servers, restarts failed services, and sends alerts |
| [MMHotline](https://github.com/monkeymaxxing/mmhotline) | Routes urgent alerts to the person on call and lets a triage agent investigate first (multi-server setup) |
| [doubleshell](https://github.com/monkeymaxxing/doubleshell) | Carries SSH over WireGuard so you can close port 22 to the internet without a laptop VPN |
| **Monkeymaxxing Stack** (this repository) | The coding-agent skill, system templates, setup helpers, and operating guides that put these tools together |

Each tool also works on its own. You do not need to learn them before starting: your coding agent installs the pinned releases and runs them for you.

## Why the Stack

### Why a tested system instead of one your coding agent invents

A coding agent can put a web app on a server in an hour. The site answers, so nothing shows you what is missing:

- Do the backups actually restore? Nobody knows until someone restores one.
- Who hears about an outage at 3 AM, and what if the server itself is frozen?
- If an intruder gets into the app, can they delete the backups?
- What changed on the server last month, and could you rebuild it from scratch?
- How do you grow when one server is no longer enough?

The Stack answers every one of these with tested templates and repeatable operating guides:

- **Alerted:** `MMWatchdog` monitors every server, and an offsite alarm in Cloudflare wakes you even if your servers go silent. In the multi-server setup, `MMHotline` runs a triage agent first so your phone rings only when a person must act.
- **Recoverable:** `pgBackRest` streams every Postgres write to locked offsite storage (Cloudflare R2 on 1-server; Backblaze B2 Compliance Lock on multi-server). Every week, an automated restore drill restores the newest backup and runs your app's check queries.
- **Secured:** Zero open web ports and zero open SSH ports from first boot. Secrets never enter AI chat. The multi-server setup moves production keys off laptops onto a 2FA-locked key server (`key01`).
- **Recorded:** Every server setting lives in your private Git systems repository. Your coding agent can rebuild any server from Git and backups.
- **Scalable:** Start on one $6/mo server or go straight to 4+ servers, and grow with tested operating guides triggered by real load or business milestones.
- **Understood:** Your coding agent explains what happens and why at each step, and writes an operating overview in your systems repository's README.

### If you were thinking of Kubernetes

Many teams treat [Kubernetes](https://kubernetes.io/) as a complete production system. Its own documentation under ["What Kubernetes is not"](https://kubernetes.io/docs/concepts/overview/) explains that Kubernetes operates at the container level and leaves databases, backups, monitoring, alerting, host OS maintenance, and SSH access to you.

The Stack covers all of those, plus zero-downtime health-checked deploys, traffic distribution across app servers, and optional load-based autoscaling - all on plain [Debian](https://www.debian.org/) servers with no cluster control plane to operate. If your app runs on Kubernetes now, see [Move from Kubernetes](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/migrations/from-kubernetes.md).

### If you use a hosting platform

Hosting platforms such as [Heroku](https://www.heroku.com/), [Render](https://render.com/), or [Fly.io](https://fly.io/) charge 10-25x more for the same server size than VPS providers such as Hetzner or OVHcloud (and big clouds charge up to ~40x more than bare metal for high NVMe database IOPS). An always-on 2 vCPU, 4 GB server costs EUR 5.99/mo at Hetzner or $5.85/mo at OVHcloud US, versus $85/mo at Render or $150/mo at Heroku (catalog prices read November 2026).

With the Stack, you own the servers, the Postgres database, the locked backups, and the monitoring, and you can move providers anytime from Git and backups. See the [platform migration guides](https://github.com/monkeymaxxing/monkeymaxxing-recipes/blob/main/migrations/README.md) for Heroku, Railway, Replit, Vercel, Render, Fly.io, and more.

## How both setups work

### 1-server setup (~$6/mo)

```text
          your users
              |
          Cloudflare (Free + R2 locked backups + outside alarm Worker)
              |
          server01 (Debian 13: Caddy + your app containers + Postgres 17 + MMWatchdog)
              ^
   your laptop (doubleshell over WireGuard + MMX + encrypted secrets vault)
```

One server (`server01`) runs Caddy, your app's web and background-job containers, Postgres 17 with continuous `pgBackRest` WAL archiving to a locked Cloudflare R2 bucket, a weekly local restore drill in a throwaway Postgres instance, and `MMWatchdog`. A free Cloudflare Worker checks in every minute as an outside alarm and probes your public `/health` URL from Cloudflare's edge. You can run multiple apps on one `server01`.

### Multi-server setup (4+ servers, from ~$24/mo)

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

Each server role is a **pool** that scales independently. The base multi-server setup runs 4 servers (`app001`, `db01`, `util01`, and `key01`). Add `db02` (5 servers, ~$30/mo) for automatic Postgres failover, `app002` (6 servers, ~$36/mo) for zero-downtime app failover, `staging01` for pre-production testing, or extra key servers (~$6/mo each) for teammates. The same pool shape scales to dozens or thousands of servers.

### Moving from 1 server to multiple servers

When an app on the 1-server setup grows into paying customers, teammates, or failover needs, tell your coding agent *"Move us to the multi-server setup."* The Stack builds the multi-server setup beside `server01` in a new systems repository, reuses your existing R2 uploads bucket, checks your Postgres driver for multi-host failover, moves the app and Postgres data with a short write pause, and retires `server01` only after everything is verified.

## What it costs

You pay your chosen providers directly at their own list prices (Hetzner Cloud Europe read 2026-11-15, ex-VAT; OVHcloud US VPS read 2026-11-17, month to month):

| Setup | Servers (2 vCPU, 4 GB each) | Hetzner Cloud (Europe) | OVHcloud VPS (US) |
| --- | --- | --- | --- |
| **1-server setup** | `server01` (1 server) | EUR 5.99/mo | $5.85/mo |
| **Multi-server base** | `app001`, `db01`, `util01`, `key01` (4 servers) | EUR 23.96/mo | $23.40/mo |
| **Multi-server + DB failover** | + `db02` (5 servers) | EUR 29.95/mo | $29.25/mo |
| **Multi-server + DB & app failover** | + `db02`, `app002` (6 servers) | EUR 35.94/mo | $35.10/mo |
| **Each extra teammate** | + 1 key server (`key02`, ...) | +EUR 5.99/mo | +$5.85/mo |

Other provider costs:

- **Cloudflare:** Free plan is $0. R2 storage is free up to 10 GB/mo, then $0.015/GB/mo. Cloudflare Workers Free covers the 1-server outside alarm.
- **Backblaze B2 (multi-server only):** First 10 GB free, then $6/TB/mo (~$0.006/GB/mo).
- **Alerts:** Pushover is $4.99 once per person/platform after a 30-day free trial; Slack, Discord, Telegram, webhooks, and email are also supported.
- **Weekly restore drill (multi-server):** One temporary server for a few minutes once a week (a few cents per run).
- **Coding agent:** Your existing Claude, Codex, Gemini, or Grok subscription or API access.

## Security: use only a coding agent you trust

**The Stack requires a coding agent you trust.** Your agent configures and runs your servers; if you would not trust an agent with that access, do not use it here.

- **In both setups:** Zero open web ports, zero open SSH ports, encrypted `age` secrets vault, and secrets stay out of AI chat (entered through hidden local prompts or generated locally).
- **In the 1-server setup:** Your SSH key, WireGuard key, and encrypted vault passphrase file live on your laptop. That keeps setup to 1 server and 2 accounts, with the trade-off that a compromised laptop can reach `server01`.
- **In the multi-server setup:** Production keys and provider tokens never sit on laptops. They live on your 2FA-locked key server (`key01`). Your laptop coding agent works through a time-limited phone-code SSH session and cannot copy keys out.

## What the setup is like

### 1-server setup (under 1 hour, ~10-15 minutes of your time)

| Part | Your time | What you do | What your agent does |
| --- | --- | --- | --- |
| **1. Your app** | ~5 min | Approve app changes once | Checks app requirements and adds CI workflow if needed |
| **2. Your server and Cloudflare** | ~5-10 min | Create one Debian 13 VPS, paste its IP, enter vault passphrase and Cloudflare key at hidden local prompts | Sets up WireGuard/doubleshell, Cloudflare tunnel, DNS, locked R2 bucket, and outside alarm Worker |
| **3. Install and go live** | 0 min | Nothing | Configures `server01`, backs up Postgres, verifies restore drill, and brings your site live |
| **4. Alerts** | ~5 min | Enter alert keys (Pushover, Slack, Discord, Telegram, webhook, or email) and confirm a test alert | Configures `MMWatchdog` and tests both local alerts and the outside alarm |

### Multi-server setup (as fast as 2 hours, ~30-35 minutes of your time)

| Part | Total time | Your time | What you do | What your agent does |
| --- | --- | --- | --- | --- |
| **1. Your app** | ~5 min | ~2 min | Approve app changes once | Gets your app ready to deploy |
| **2. Your accounts** | ~25 min | ~20 min | Create missing accounts (VPS, Cloudflare, Backblaze B2, GitHub), supply keys via hidden prompts, approve real monthly prices | Checks keys, builds your key server (`key01`), orders servers, configures accounts |
| **3. Your keys locked away** | ~5 min | ~5 min | Save console password and recovery passphrase, scan one 2FA phone code | Locks your key server (`key01`) |
| **4. Your servers** | ~40 min | 0 min | Nothing (laptop can sleep) | Installs everything on `app001`, `db01`, `util01`, runs backups, proves a restore drill |
| **5. Live** | ~15 min | 0 min | Nothing | Verifies your live site and runs the first release |

Phone alerts follow in ~15 minutes (~5 minutes of your time). The triage agent, offsite status page, and written operating handover follow whenever you want them.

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

Copy the directory rather than symlinking it so coding agents in auto mode can read the skill without prompting on every file. Always use a tagged release (such as `v0.1.0`), not `main`: released tags pin verified software archives.

When GitHub is unavailable, clone from the GitLab mirror at [gitlab.com/monkeymaxxing/monkeymaxxing-stack](https://gitlab.com/monkeymaxxing/monkeymaxxing-stack).

To upgrade the skill later, fetch tags, check out the new release tag, and replace the copied skill directory. Your running servers never change until you ask your agent to run the [upgrade operating guide](skills/monkeymaxxing-stack/systems_repository_template/operating_guides/upgrade_to_a_new_stack_version.md).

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
| [The design](docs/design.md) | Reasons behind every architectural choice in both setups |

## New releases and security fixes

To hear about new releases, security fixes, and videos, sign up for [Monkeymaxxing updates by email](https://monkeymaxxing.com/updates/).

## Contributing

Report a bug or propose a change on GitHub as [CONTRIBUTING.md](CONTRIBUTING.md) describes. [AGENTS.md](AGENTS.md) is the starting point for working on this repository. [docs/acceptance.md](docs/acceptance.md) lists required outcomes, [docs/design.md](docs/design.md) records design reasons, and [docs/testing.md](docs/testing.md) explains how to test changes.

## License

Apache License 2.0. Included dependencies keep their own licenses.
