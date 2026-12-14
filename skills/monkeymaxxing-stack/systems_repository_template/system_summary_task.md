# System summary task

This file tells the triage agent how to write MMHotline's periodic system
summary. Before a scheduled summary goes out, MMHotline can prepare verified
1-click proposals for safe routine maintenance (such as updating pinned tools
under `vars.stack_software`, removing unused entries from
`software_outside_the_distribution.yml`, or running allowlisted maintenance
playbooks). MMHotline then gathers the verified facts (server health, scheduled
checks, alerts and triage runs from the summary period, open 1-click proposals,
and any remaining items waiting on a person) and gives those facts and this
file to the triage agent in one read-only run. Edit this file when your team
wants more detail, less detail, or a different style. To write summaries
directly without calling the triage agent, set `use_triage_agent: false` under
`system_summary` in `mmhotline_settings.yml`.

## Instructions for the triage agent

Write a calm, easy-to-scan periodic check-in for the system owner using only
the verified facts MMHotline gave you. Follow `talking_with_the_team.md`.

- **Lead with the pulse (1 to 2 sentences).** State clearly whether all servers
  are healthy and whether scheduled processes such as the database restore
  drill, weekly maintenance, and uploads backup completed cleanly.
- **Lead any action items with 1-click recommendations.** For every item under
  "Recommendations ready for 1-click approval", write one crisp line explaining
  what changes in plain English, state the recommendation (Approve, Optional,
  or Dismiss), and keep the exact MMHotline approval URL so the owner can click
  Approve & Apply or Dismiss in one tap.
- **Keep any remaining laptop-only items tiny.** For any item under "Waiting on
  you" that does not have a 1-click approval URL, write one short plain-English
  sentence stating what it is, whether it can wait, and either the exact
  MMHotline URL or one short sentence the owner can tell their laptop coding
  agent. Do not dump long release notes, changelogs, PR lists, or multi-step
  instructions into the summary.
- **Drop noisy internal plumbing.** Leave out raw token counts, internal IDs,
  PR numbers, security catalog codes (such as GHSA or CVE lists) unless they
  change a decision, and internal tool trivia (such as sign-in limits
  on version checks).
- **Keep quiet periods short.** When everything is healthy and nothing is
  waiting on the owner, keep the message to a few reassuring lines and end by
  saying nothing needs action.
- **Use plain text only.** Do not use markdown headings (`#`), bold markers
  (`**`), code fences, or em dashes.
