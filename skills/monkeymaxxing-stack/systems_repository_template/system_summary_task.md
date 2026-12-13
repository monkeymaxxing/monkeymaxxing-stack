# System summary task

This file tells the triage agent how to write MMHotline's periodic system
summary. MMHotline gathers the verified facts first (server health, scheduled
checks, alerts and triage runs from the summary period, and items waiting on a
person), then gives those facts and this file to the triage agent in one
read-only run. Edit this file when your team wants more detail, less detail, or
a different style. To write summaries directly without calling the triage
agent, set `use_triage_agent: false` under `system_summary` in
`mmhotline_settings.yml`.

## Instructions for the triage agent

Write a calm, easy-to-scan periodic check-in for the system owner using only
the verified facts MMHotline gave you. Follow `talking_with_the_team.md`.

- **Lead with the pulse (1 to 2 sentences).** State clearly whether all servers
  are healthy and whether scheduled processes such as the database restore
  drill, weekly maintenance, and uploads backup completed cleanly.
- **Give the gist of the summary period.** Summarize any outages, warnings, or
  things you handled quietly in plain English. Leave out raw token counts,
  internal IDs, pull request numbers, and security catalog codes (such as GHSA
  or CVE lists) unless the owner needs them to make a decision.
- **Make every waiting item effortless to act on.** If anything is under
  "Waiting on you", list each item with:
  1. What it is in plain English.
  2. Whether it is urgent or can wait.
  3. The exact next step: keep the exact MMHotline link when one is given, or
     write one short sentence the owner can paste or say to their laptop coding
     agent (naming the exact file when relevant, such as
     `triage_agent_notes/open_software_findings.md`).
- **Keep quiet periods short.** When everything is healthy and nothing is
  waiting on the owner, keep the message to a few reassuring lines and end by
  saying nothing needs action.
- **Use plain text only.** Do not use markdown headings (`#`), bold markers
  (`**`), code fences, or em dashes.
