# Working on the Monkeymaxxing Stack

## Product goal

A developer or startup founder's coding agent takes their web app from a repo
to a live, quiet production system in their own accounts - starting either
with the **1-server setup** (`~$6/mo`, 1 server, 2 accounts) or the
**multi-server setup** (`4+ servers, from ~$24/mo`, locked key server,
automatic Postgres failover once `db02` is added, and AI triage agent) - and
can later move from 1 server to multiple servers with no app rewrite.

- **Ease is the security goal:** Setup feels like steady progress, not an exam.
  The agent and APIs do the heavy lifting while the person decides and watches.
- **Quiet and hands-off:** Alert only when a person must act; upgrade only for
  a real reason; reject operational theater.
- **The coding agent is trusted:** Never build fences against the team's coding
  agent. Keep secrets out of agent logs, off laptops (in the multi-server
  setup), and away from outsiders.
- **Text rules beat code:** Teach a coding agent a nuance with a clear rule in
  the guide; never add code or checks where a text rule works.

## Repository layout

- `skills/monkeymaxxing-stack/SKILL.md`: thin entry router that checks
  migration intent first, routes existing systems repos by `setup_shape`, and
  asks stakes questions before recommending a starting setup for a new app.
- `skills/monkeymaxxing-stack/multi_server_guide.md` and
  `skills/monkeymaxxing-stack/systems_repository_template/`: multi-server setup
  guide, template, playbooks, roles, initial setup, and `operating_guides/`.
- `skills/monkeymaxxing-stack/one_server/`: 1-server setup guide (`GUIDE.md`),
  template (`systems_repository_template/`), and single-source Cloudflare
  Worker outside alarm (`worker/outside_alarm_worker.js` + test).
- `skills/monkeymaxxing-stack/files_for_your_app/`: shared CI workflow, seed
  guide, and multi-host Postgres driver guides (copied into app repositories).
- `set_up_outside_services/`: Go CLI run on the multi-server key server
  (`key01`).
- `set_up_single_server/`: Go CLI run on the developer's laptop for the
  1-server setup.
- `tests/`: flat Python test suite covering multi-server tests, `one_server_*`
  tests, and `shared_app_contract_test.py`.

## Rules for changes

- Read [`docs/design.md`](docs/design.md) before changing any file.
- Use canonical terminology everywhere: **1-server setup** (`server01`),
  **Multi-server setup**, **key server** (`key01`), **operating guides**
  (`operating_guides/`), **outside alarm**, and **restore drill**.
- Write documentation in Plain English, as
  [Talking with the team](skills/monkeymaxxing-stack/systems_repository_template/talking_with_the_team.md)
  describes. Never use em dashes or en dashes.
- Follow the [acceptance contracts](docs/acceptance.md) when changing behavior
  or what the user reads or hears.
- Both templates ship setup-only values empty (so `mmx validate` on a bare
  template refuses by design). Example domains and addresses use documentation
  ranges (`example.com`, `203.0.113.0/24`).
- Follow [`docs/testing.md`](docs/testing.md) for testing changes:
  - Python suite: every `tests/*_test.py` (including `one_server_*_test.py` and
    `shared_app_contract_test.py`) with `MMX_BINARY` set.
  - Worker suite: `node --test skills/monkeymaxxing-stack/one_server/worker/outside_alarm_worker_test.mjs`.
  - Go modules: `go vet ./...`, `go test ./...`, and pinned-toolchain
    `"$(go env GOROOT)/bin/gofmt" -l .` in both `set_up_outside_services/` and
    `set_up_single_server/`.
- Write for a stranger who never saw how this repository was made: no machine
  names, paths, or accounts of the people who build the Stack.
