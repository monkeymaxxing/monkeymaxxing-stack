---
name: monkeymaxxing-stack
description: Builds and runs the Monkeymaxxing Stack, a production system for web apps in the team's own accounts behind Cloudflare, from a 1-server setup (about $6/mo) to a multi-server setup (4+ servers, from about $24/mo, with locked key server, automatic Postgres failover, and triage agent). Use when a developer or founder wants production hosting, wants to compare or plan a setup for their app, wants to move from 1 server to multiple servers, or works in a repository with monkeymaxxing_stack_checklist.yml. Use to deploy, roll back, scale, add or replace servers, recover, or review the system.
---

# The Monkeymaxxing Stack

One open-source production system, two starting setups chosen by **what is at
stake** (not founder count), with one shared set of app requirements so moving
from 1 server to multiple servers needs no app rewrite:

| Setup | Servers & typical cost | Accounts | When it fits |
| --- | --- | --- | --- |
| **1-server setup** (`setup_shape: one-server`) | 1 Debian 13 server (`server01`, about $6/mo) | 2: any VPS provider + Cloudflare (Free + R2) | Side projects, prototypes, early launches where one person administers the server and a 30-minute rebuild outage is acceptable |
| **Multi-server setup** (`setup_shape: multi-server`) | 4 servers base (about $24/mo: `app001`, `db01`, `util01`, `key01`); 5 servers (about $30/mo) with spare Postgres `db02` for automatic failover; 6 servers (about $36/mo) with a second app server `app002`; +1 key server (about $6/mo) per extra teammate | 3: VPS provider + Cloudflare + Backblaze B2 | Paying customers, data you cannot afford to lose, more than one person needing server access, stolen-laptop protection, or 3 AM alert triage |

**Stop and route first.** Read ONLY the single guide that matches the situation
below. Do not load both `one_server/GUIDE.md` and `multi_server_guide.md` into
context for ordinary work (one exception: when a user on a 1-server setup
explicitly asks to adapt a single multi-server feature onto their personal
1-server setup, you may read the specific multi-server role or guide as
reference).

## Route in this exact order

### 1. Moving from 1 server to multiple servers (check this FIRST)

If the user is in a `setup_shape: one-server` systems repository (or mentions
an existing `server01`) **and** asks to move to multiple servers (or says they
now have paying customers, teammates needing access, or need automatic database
failover):

1. Open [`multi_server_guide.md`](multi_server_guide.md) and
   [`systems_repository_template/operating_guides/move_from_one_server.md`](systems_repository_template/operating_guides/move_from_one_server.md).
2. Explain the parallel-build move plainly: the multi-server setup is built
   beside `server01` in a new systems repository, the app moves first with no
   app rewrite (checking multi-host Postgres driver support before enabling
   failover), the R2 uploads bucket is reused, Postgres data moves with a short
   write pause, and `server01` is retired only after the new system is verified.

### 2. An existing systems repository (ordinary work)

Check `monkeymaxxing_stack_checklist.yml` in the systems repository:

- If `setup_shape: one-server`: read [`one_server/GUIDE.md`](one_server/GUIDE.md)
  and the systems repository's own `AGENTS.md`. Do not load
  `multi_server_guide.md` for ordinary work (read only the specific multi-server
  role or guide as reference if the user explicitly asks to add a single
  multi-server feature to their 1-server setup).
- If `setup_shape: multi-server` (or if `setup_shape` is absent on an older
  multi-server repository): read [`multi_server_guide.md`](multi_server_guide.md)
  and the systems repository's own `AGENTS.md`. Do not load
  `one_server/GUIDE.md`.

### 3. A new app or planning request (no systems repository yet)

If the user already named which setup they want (for example, "Set up the
1-server setup" or "Set up the multi-server setup") and did not ask to plan or
compare first, skip the stakes questions and load ONLY that guide immediately:
- 1-server setup -> [`one_server/GUIDE.md`](one_server/GUIDE.md)
- Multi-server setup -> [`multi_server_guide.md`](multi_server_guide.md)

Otherwise, when the user asks to plan, compare, or set up production hosting
without naming a setup:

1. **Inspect the app first.** Read the app repository to see its framework,
   database, background jobs, file uploads, and `Containerfile`/`Dockerfile`.
   If the user asked for a plan without installing or changing anything yet,
   **do not install tools or change any files** until they approve.
2. **Ask only the stakes questions the code cannot reveal** (2 to 3 short
   questions in one turn), and wait for the user's answers before recommending a
   setup or printing the pricing breakdown:
   - Does this app have paying customers or data you cannot afford to lose?
   - Does anyone besides you need server access?
   - Would a few hours of downtime while rebuilding a server from backups be OK?
3. **Recommend one setup clearly** based on their answers (never on headcount
   alone - a one-person team with paying customers or irreplaceable data should be
   recommended the multi-server setup):
   - **Recommended setup and exact server count:** `1` server (about $6/mo), `4`
     servers base (about $24/mo), `5` servers with automatic Postgres failover
     (about $30/mo), or `6` servers with a second app server (about $36/mo), plus `+$6/mo`
     per extra teammate's key server if relevant.
   - **Required accounts:** 2 accounts for 1-server (any VPS + Cloudflare), or
     3 accounts for multi-server (VPS + Cloudflare + Backblaze B2).
   - **App changes needed** (if any) to meet the shared app requirements
     (Postgres, R2 for uploads, `Containerfile`, a health URL such as `/up` or
     `/health`, `PORT`, `WEB_CONCURRENCY`, separate migrate/web/jobs commands,
     plus multi-host Postgres driver check if adding `db02`).
   - **Honest failure and security limits** of the recommended setup:
     - For **1-server**: if `server01` fails, the site is down until rebuilt
       from Git and R2 backups (about 30 minutes); keys live in an encrypted vault
       on your laptop (kept out of AI chat, no separate key server); the
       Cloudflare account owner can remove R2 Bucket Lock; alerts go straight
       to you with no triage agent.
     - For **Multi-server (4 servers base)**: if `app001` or `db01` fails, the
       site pauses until replaced unless you add `db02` (5th server, automatic
       Postgres failover) and/or `app002` (6th server, zero-downtime app
       failover). Keys live on your locked key server (`key01`), Backblaze B2
       Compliance Lock stops even the account owner from deleting backups
       early, and the triage agent investigates alerts first.
   - If the user shared their current hosting bill, compare the monthly costs.
4. **Wait for approval.** Once the user approves the setup, load **only** the
   chosen guide:
   - 1-server setup -> [`one_server/GUIDE.md`](one_server/GUIDE.md)
   - Multi-server setup -> [`multi_server_guide.md`](multi_server_guide.md)

### 4. Refusals that apply to both setups

- **No Cloudflare in front:** Say plainly that the Stack does not fit because
  Cloudflare is its front door, then stop.
- **Unrelated existing servers:** Say plainly that the Stack builds fresh
  Debian 13 servers beside an existing system (never runs MMX against servers
  it did not build), then stop until the user asks to build beside them.
- **Trusted coding agent required:** Both setups require a coding agent the
  user trusts, because the agent configures and runs their servers. Never ask
  the user to paste a secret into the chat.

### 5. Sharing feedback and supporting the project

If the person gets stuck, wants to share feedback (good or bad), finishes a
working setup, or says yes to starring the Stack on GitHub, read
[`reporting_feedback.md`](reporting_feedback.md) and follow it. Never send
feedback or run `gh` to check or star a repository without the person's
explicit approval.

## Where each file lives in this skill

- [`reporting_feedback.md`](reporting_feedback.md) - Opt-in rules for sharing scrubbed feedback and starring the Stack on GitHub
- [`one_server/GUIDE.md`](one_server/GUIDE.md) and [`one_server/systems_repository_template/`](one_server/systems_repository_template/) - 1-server setup instructions and template
- [`one_server/worker/outside_alarm_worker.js`](one_server/worker/outside_alarm_worker.js) - Cloudflare Worker outside alarm for the 1-server setup
- [`multi_server_guide.md`](multi_server_guide.md) and [`systems_repository_template/`](systems_repository_template/) - Multi-server setup instructions and template
- [`files_for_your_app/`](files_for_your_app/) - Shared CI workflow, seed-command guide, and multi-host Postgres driver guides (for app repositories, never the systems repository)
