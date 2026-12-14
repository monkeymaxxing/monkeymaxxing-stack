# A running Stack system, day to day

This page says how a Monkeymaxxing Stack system behaves after the setup:
what happens when a server fails, what an intruder can reach, how your team
works on the servers, how you hear about a problem, how a release goes live,
and how the system grows. The [README](../README.md) gives the overview.

The waiting times and limits on this page are the defaults of settings.
Your team can change each one, and your own system's README, which the
setup writes, shows your values.

## What happens when a server fails at night

The base multi-server setup has one
app server and one database server. If `app001` or `db01` fails, your site
stops until the failed server is replaced. MMWatchdog on `util01` checks
your site. When your site stops answering, MMWatchdog sends an SOS, the
urgent alert, to MMHotline. MMHotline first gives the triage agent time to
investigate. Then the SOS wakes the person on call; while the triage agent
replaces a failed server, the SOS waits longer and wakes the person only if
the replacement fails or takes too long.

Two settings decide how soon the phone rings: how long your site must fail
before MMWatchdog sends the SOS, and how long the SOS waits for the triage
agent. By default, MMWatchdog sends the SOS after your site fails for 30
seconds, and the SOS waits three minutes for the triage agent. Your team
can change both settings.

When your team lets the triage agent do server work, the triage agent
replaces a failed app server by itself and tells you, and the same goes for
jobs servers and load-balancer servers once your system has them. Otherwise,
the person on call approves the replacement once, and the triage agent does
the rest.

A failed database server or a failed `util01` always needs a person: the
person on call tells the coding agent, and the coding agent replaces the
server by an operating guide.

When `db01` is replaced, the new database server gets the data from the
backups. With the Stack's default backup settings, the aim is to lose no
more than about one minute of database changes. The weekly restore drill
measures the real figure for your system.

If `util01` fails, your site keeps running. The checks that run on `util01`
stop, and the two alarms under
["How you hear about a problem"](#how-you-hear-about-a-problem) reach your
phone.

## What an intruder can reach who breaks into your app

The intruder can
read and change what your app can read and change. So the intruder reaches
the app's database, the app's uploaded files, and the app's keys for
outside services, such as a payment service. The intruder cannot delete or
change your stored database backups. The app servers hold no backup key,
and Object Lock protects each stored backup, even from the account's owner.
The intruder cannot log in to another server, because every server accepts
SSH logins only from the key servers and from `util01`.

After a break-in, pgBackRest can restore the database to a minute before
the break-in. The intruder can delete or overwrite uploaded files. When your
app keeps uploaded files, `util01` copies the uploaded files to Backblaze
every night by default. Backblaze keeps the earlier versions of the
uploaded files for a number of days that a setting names, 14 days by
default.

The operating guide "Respond to a break-in" starts with finding out
how the intruder got in. The most common way in is your app. For a
break-in through your app, the operating guide stops the harm,
replaces the app's keys, and puts the data back. Every key server and the triage
agent keep working, because you need their help. The operating guide
covers every other way in too, such as a stolen login at an outside
company, and says how to replace the keys that the intruder reached.

## Your key server

1. **A server of your own.** Your key server is a small server at your
   server provider, in a different location from production. A location is
   one of the server provider's data centers. So an outage of production's
   location leaves your tools available.
2. **Your laptop holds no production key.** Most developers keep their
   production keys in their home directory, where any program that runs as
   them can copy the keys and send them away. One poisoned package is
   enough. With the Stack, the production key stays on your key server, so your
   laptop has nothing to copy. From your laptop, you log in to your key server
   with an SSH key and a phone code. A phone code is a six-digit code from
   an authenticator app on your phone, so a copied login key alone opens
   nothing. And only the key servers and the utility server can log in to the
   production servers.
3. **Two Unix accounts.** The key server has your account and the coding agent's
   account. Your production SSH key and your API tokens stay in your
   account. When the coding agent connects to a server, the key server signs with
   your key for the coding agent. So your coding agent can use the key and
   the tokens, but your coding agent cannot read the key or the tokens. A
   mistake then cannot copy your own secrets into the coding agent's
   conversation, which the coding agent's provider stores.
4. **The lock-out button.** The lock-out button is the command
   `sudo lock-everyone-out`. The lock-out button is for a few narrow
   cases, where a way to administer the servers is in the wrong hands,
   such as a suspect utility server. For a break-in through your app, do
   not use the lock-out button: the lock-out button would cut off the
   helpers you need. You run the lock-out button on your key server. After the
   lock-out, your key server is the only way into the
   servers. You and your coding agent keep working from your key server. Every
   other key server loses access to the servers, and the triage agent stops. Your
   coding agent can give you the command, but only you run the lock-out
   button.

The servers and the key servers talk over [WireGuard](https://www.wireguard.com/), an encrypted private
network. WireGuard's port is the only port that a server opens to the
internet. A lost laptop, a lost phone, and a lost key server each have an
operating guide.

Two coding agents have two jobs. Your coding agent runs on your laptop and
does both the app work and the systems work. For the systems work, it acts
through your key server, with its own login there (`ssh key01-agent`),
and never copies the keys the key server holds. No coding agent runs on
the key server. The triage agent is a separate coding agent that
MMHotline runs on `util01` for each alert.

## How you hear about a problem

1. **MMWatchdog checks every server.** MMWatchdog runs on every server, and
   most checks run every minute. Every server reports to MMWatchdog's fleet
   hub on `util01`, so the fleet hub notices a server that goes silent.
2. **MMHotline alerts the person on call.** MMHotline's on-call schedule
   says who is on call. An SOS wakes the person on call, even at night, and
   repeats until someone claims the SOS. Claiming an SOS means "I am
   handling the problem". A warn alert reaches your phone once. By default,
   personal contact methods (Pushover, email, and private Telegram chats)
   receive SOS and warn alerts only; info alerts stay on MMHotline's
   dashboard unless a person turns them on.
   MMHotline's dashboard shows every open incident. [Cloudflare Access](https://www.cloudflare.com/zero-trust/products/access/), a
   sign-in for your team using Passkeys or an emailed one-time PIN (30-day
   sessions), protects the dashboard.
3. **The triage agent works first, within your settings.** One setting
   says how long an SOS waits for the
   triage agent before the phone rings, three minutes by default (seven
   minutes from the start of a server replacement). If the
   problem ends during the wait, nobody is woken. A warn alert that the
   triage agent takes up waits 15 minutes by default: when the triage agent's
   report names the warning, you hear the triage agent's own message instead,
   or nothing on your phone when the triage agent handles it at the info
   level. If the triage agent
   cannot run, or the triage agent reports an SOS, the phone rings at once.
   Another setting says which fixes run without your approval. In the default settings, a routine fix
   that cannot lose data runs at once and is reported, such as a restart of
   a failed service. Every other fix waits for your approval. The triage
   agent's fix is a commit too.
4. **Two alarms cover a silent `util01`.** MMHotline runs on `util01`, so a
   failed `util01` cannot alert you about `util01`. First, `app001` and
   `db01` watch `util01`. If `util01` goes silent, `app001` and `db01` alert
   the phones directly through Pushover. Second, the MMHotline-down alarm is
   a small program that runs in your Cloudflare account, not on your
   servers. MMHotline checks in with the
   MMHotline-down alarm every minute. If the check-ins stop, the
   MMHotline-down alarm wakes the person on call. The MMHotline-down alarm
   works even while every server is down. A setting names each waiting
   time. By default, `app001` and `db01` alert after two minutes. The
   MMHotline-down alarm wakes the person on call after five minutes, and
   the backup person after ten minutes.
5. **The status page tells your customers.** The status page is a public
   page that Cloudflare serves from your Cloudflare account, and a person on your team posts each
   notice. The status page works while every server is down.
6. **A quiet periodic system summary with 1-click recommendations confirms everything is still working.**
   By default every Monday at 09:00 in your team's time zone (`every_days: 7`,
   configurable from `1` to `365` days), MMHotline prepares verified 1-click
   proposals for routine maintenance (such as pinned software updates, removing
   unused entries from `software_outside_the_distribution.yml`, or allowlisted
   maintenance playbooks), gathers the verified facts (server health, scheduled
   jobs such as the database restore drill and weekly maintenance, alerts and
   triage activity from the summary period, open 1-click recommendations, and
   anything remaining that waits on a person), and asks the triage agent to
   write a short, plain-English check-in with direct approval links (falling
   back directly to MMHotline's facts summary if the agent is unavailable). An
   administrator can click **Approve & Apply** or **Dismiss** directly in
   MMHotline without opening a laptop. Customize the tone or detail level in
   `system_summary_task.md`, change `every_days` or set
   `use_triage_agent: false` under `system_summary` in `mmhotline_settings.yml`.
   It goes to whichever contact methods you opted in (Pushover quietly with no
   sound by default, or email, Slack, Telegram, or a webhook; never phone
   calls). Leave `system_summary` out of `mmhotline_settings.yml` to turn it
   off.
7. **Pinned coding-agent harnesses stay up to date automatically.**
   Claude Code updates automatically through Anthropic's signed apt repository.
   When you run Codex, Gemini (Antigravity CLI, `agy`), or Grok, MMHotline's
   `triage_agent.auto_update_coding_agent` setting (weekly with a 72-hour
   release cooldown by default) checks the vendor's release source directly,
   skips drafts, prereleases, and major-version jumps, verifies the release's
   integrity and pins its SHA-256, deploys only
   `playbooks/update_coding_agent.yml`, and runs a real sandboxed binary smoke
   check. On success, it stays quiet and adds one calm line to the next
   periodic system summary. If deployment or the smoke check fails, MMHotline
   reverts the pin, re-runs `playbooks/update_coding_agent.yml`, blacklists
   that broken release from automatic retries, and sends a warning alert. Core
   fleet tools (`mmx`, `mmhotline`, `mmwatchdog`, `doubleshell`, `litestream`,
   `rclone`) always stay on 1-click **Approve & Apply** proposals.

## How a release of your app goes live

A release works like every other change. Your app is packaged as a
container image, and a registry stores the image, such as your Git host's
registry. Each image version has an image tag.

The Stack recommends CI, a build service such as GitHub Actions, to test
your app, build the image, and push the image to the registry. The Stack
gives you a ready GitHub Actions file for that. With CI, no password that
can publish an image is on your laptop or on your key server. Without
CI, your coding agent tests your app and builds the image on your laptop,
only inside a container, and pushes the image with your own registry login;
app code never builds on your key server.

Your coding agent writes the
new image tag into the systems repository, commits, pushes, and starts an
MMX run. MMX starts the new version beside the old version on the app
servers. MMX switches the requests to the new version only after the new
version passes a health check on every app server. If the new version
fails the health check, your users stay on the old version. A setting says
whether your coding agent asks for your approval before a release to
production. By default, your coding agent asks.

## How the system grows

The first growth step for most teams is a second app server, which keeps
the site up while one app server fails. After that, with server work on, the
triage agent adds and removes app servers with the load. Without server
work, the triage agent tells you when the app servers' CPU use stays too
high, and your
coding agent adds one, by the operating guide "Add an app server". The
web server [Caddy](https://caddyserver.com/) on each app server spreads the requests over all app
servers. If one app server fails, the remaining app server keeps serving
requests, and some users see errors for a few seconds.

Besides the two common operating guides, "Add an app server" and
"Replace a server", five operating guides each add a part when the part's trigger arrives. A trigger is a
measured warning or an event:

- **A second database server,** when your first paying customers arrive.
  The second database server is a replica: a database server that keeps a
  live copy of the data. If the first database server fails, the replica
  takes over automatically, and database writes fail for about a minute.
- **[PgBouncer](https://www.pgbouncer.org/),** when Postgres warns about the number of connections.
- **Jobs servers,** when background jobs compete with requests for the app
  servers' CPU.
- **Reads from replicas,** when a database server's CPU warning arrives and
  most of the database work is reads.
- **Load-balancer servers,** when the app pool reaches about 20 servers ([why app servers handle load balancing until then](architecture-faq.md#why-run-caddy-and-cloudflare-tunnel-on-the-app-servers-up-to-about-20-servers-instead-of-dedicated-load-balancers)).
