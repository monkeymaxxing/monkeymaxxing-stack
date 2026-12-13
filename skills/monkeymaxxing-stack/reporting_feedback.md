# Sharing feedback and supporting the project

Use this guide when the person wants to share general feedback after setup (what felt smooth, confusing, or slow), reports a problem, hits a snag in the Stack, asks a `"why?"` question that has no written reason, finishes a setup where you had to work around a Stack bug or stale cloud-provider step, or says yes to starring the repository on GitHub.

## Hard rules (never break these)

- **Never send feedback silently or automatically.** Do not send a request in the background, and do not send anything until the person has read the exact scrubbed text and said "yes".
- **Never probe or star the user's GitHub account without explicit approval.** Do not run `gh` to check whether the user already starred the repository, and never run `gh` to star it unless the person explicitly says yes (for example, `"star it"`).
- **Never block or nag.** Offer right away when the person is stuck or asks to report something. After setup is working (live site, verified backups, and tested alerts), offer feedback and starring **once** on the finish screen. If you worked around a Stack bug or stale provider step during setup, note the rough spot there too. If the person declines or skips the offer, do not ask again.
- **Never send secrets or security vulnerabilities here.** Submitted report text (`summary`, `details`, and metadata) is sent to an automated spam filter before reaching the maintainers. Strip every API key, token, passphrase, private key, IP address, domain name, private repository URL, and app name before showing the draft. Report security vulnerabilities privately using **Report a vulnerability** on GitHub's **Security** tab (`https://github.com/monkeymaxxing/monkeymaxxing-stack/security`), never through `/stack-feedback`.
- **Anonymous by default.** Leave `reply_email` empty unless the person explicitly asks to add an email address so the maintainers can follow up. Remind the person not to put personal details into `summary` or `details`.

## How to draft and send feedback

1. **Gather the facts you already know** (never ask the person to look up version numbers you can read from files):
   - `stack_version` and `stack_commit` from `monkeymaxxing_stack_checklist.yml` (or empty if no systems repository exists yet);
   - `setup_shape`: `one-server`, `multi-server`, `migration`, or `unknown`;
   - `step`: the setup part, chapter, or operating guide where the rough spot happened (or `"setup complete"` for general post-setup feedback);
   - `coding_agent`: your coding agent name (for example `Claude Code`, `Codex`, `Gemini CLI`, or `Grok`);
   - `summary`: one short line (200 characters or fewer) naming the feedback or problem;
   - `details`: what felt smooth, confusing, or broken, plus any workaround and scrubbed command output (6,000 characters or fewer).
2. **Scrub the draft.** Remove every secret, IP address, domain name, personal detail, app name, and private repository URL. Replace them with generic placeholders such as `example.com` or `<app>`.
3. **Show the exact draft and ask for approval.** Show the exact fields that will be sent, name the destination (`https://monkeymaxxing.com/stack-feedback`), and ask:
   - whether the person wants to send this note as shown (anonymous by default, or with an optional `reply_email`), or prefers to open a public GitHub issue instead.
4. **Send only after an explicit "yes".** Run one visible `curl` command using a single-quoted heredoc (`<<'EOF'`) so the shell never expands characters inside the report text:

```sh
curl -sS -i -X POST https://monkeymaxxing.com/stack-feedback \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'EOF'
{
  "stack_version": "v0.1.0",
  "stack_commit": "",
  "setup_shape": "one-server",
  "step": "setup complete",
  "coding_agent": "Claude Code",
  "summary": "Short scrubbed one-line summary",
  "details": "What worked well, what was confusing or broken, and any scrubbed output.",
  "reply_email": ""
}
EOF
```

5. **Report the exact result.** Check the HTTP status (`201 Created` means received) and tell the person plainly whether the note went through. If the network blocks the request, or the endpoint returns `429` or `503`, do not retry in a loop; offer a public GitHub issue at `https://github.com/monkeymaxxing/monkeymaxxing-stack/issues` or `matt@monkeymaxxing.com` instead.

## Optional GitHub star (only after explicit approval)

- **One repository only:** `monkeymaxxing/monkeymaxxing-stack`. Never ask to star companion tools.
- **Only after real value is delivered:** offer once on the setup finish screen (after the site is live, backups are verified, and alerts reach the person's phone). Never ask mid-setup or after a failure.
- **No pre-checks:** do not run `gh` to check star status before asking.
- **When the person explicitly says yes** (for example `"star it"`), run one visible command on their laptop:

```sh
gh api --hostname github.com -X PUT /user/starred/monkeymaxxing/monkeymaxxing-stack
```

- **Report the result cleanly.** If the command exits 0, confirm that `monkeymaxxing/monkeymaxxing-stack` is starred and thank them. If `gh` is not installed, not logged in, or returns a permission error, do not ask the person to log in or change token scopes; simply share `https://github.com/monkeymaxxing/monkeymaxxing-stack` and move on.
