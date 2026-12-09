# Reporting friction, bugs, or setup rough spots

Use this guide when the person wants to report a problem, hits a snag in the Stack, asks a `"why?"` question that has no written reason, or finishes a setup where you had to work around a Stack bug or stale cloud-provider step.

## Hard rules (never break these)

- **Never send feedback silently or automatically.** Do not send a request in the background, and do not send anything until the person has read the exact scrubbed text and said "yes".
- **Never block or nag.** Offer right away when the person is stuck or asks to report something. If you quietly worked around a Stack bug or stale provider step during setup, note the rough spot and offer **once** at the end after setup finishes. If the person declines or skips the offer, do not ask again.
- **Never send secrets or security vulnerabilities here.** Submitted report text (`summary`, `details`, and metadata) is sent to an automated spam filter before reaching the maintainers. Strip every API key, token, passphrase, private key, IP address, domain name, private repository URL, and app name before showing the draft. Report security vulnerabilities privately using **Report a vulnerability** on GitHub's **Security** tab (`https://github.com/monkeymaxxing/monkeymaxxing-stack/security`), never through `/stack-feedback`.
- **Anonymous by default.** Leave `reply_email` empty unless the person explicitly asks to add an email address so the maintainers can follow up. Remind the person not to put personal details into `summary` or `details`.

## How to draft and send a report

1. **Gather the facts you already know** (never ask the person to look up version numbers you can read from files):
   - `stack_version` and `stack_commit` from `monkeymaxxing_stack_checklist.yml` (or empty if no systems repository exists yet);
   - `setup_shape`: `one-server`, `multi-server`, `migration`, or `unknown`;
   - `step`: the setup part, chapter, or operating guide where the rough spot happened;
   - `coding_agent`: your coding agent name (for example `Claude Code`, `Codex`, `Gemini CLI`, or `Grok`);
   - `summary`: one short line (200 characters or fewer) naming the problem;
   - `details`: what was expected, what happened, any workaround you used, and scrubbed command output (6,000 characters or fewer).
2. **Scrub the draft.** Remove every secret, IP address, domain name, personal detail, app name, and private repository URL. Replace them with generic placeholders such as `example.com` or `<app>`.
3. **Show the exact draft and ask for approval.** Show the exact fields that will be sent, name the destination (`https://monkeymaxxing.com/stack-feedback`), and ask:
   - whether the person wants to send this report as shown (anonymous by default, or with an optional `reply_email`), or prefers to open a public GitHub issue instead.
4. **Send only after an explicit "yes".** Run one visible `curl` command using a single-quoted heredoc (`<<'EOF'`) so the shell never expands characters inside the report text:

```sh
curl -sS -i -X POST https://monkeymaxxing.com/stack-feedback \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'EOF'
{
  "stack_version": "v0.10.0",
  "stack_commit": "",
  "setup_shape": "one-server",
  "step": "2. Your server and Cloudflare",
  "coding_agent": "Claude Code",
  "summary": "Short scrubbed one-line summary",
  "details": "What happened, scrubbed output, and any workaround.",
  "reply_email": ""
}
EOF
```

5. **Report the exact result.** Check the HTTP status (`201 Created` means received) and tell the person plainly whether the report went through. If the network blocks the request, or the endpoint returns `429` or `503`, do not retry in a loop; offer a public GitHub issue at `https://github.com/monkeymaxxing/monkeymaxxing-stack/issues` or `matt@monkeymaxxing.com` instead.
