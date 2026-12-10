# Upgrade to a new Stack version

A stable system upgrades only for a reason: a flaw that attackers exploit,
support that ends, or something the person needs. Otherwise it stays on
the version it has. You know the end-of-support dates of the Debian
release, Postgres, and the pinned programs, and raise one when it matters.

**When:** a new Monkeymaxxing Stack release is out, or the template in the installed skill
changed since `stack_commit` in `monkeymaxxing_stack_checklist.yml`, and the
person asks to upgrade.

**What this does:** you compare the new version's template with the one
this system was copied from, carry each change into this repository while
keeping the person's own values, and apply it with one `one_server` run.
A new skill version never changes a running system by itself.

**Who acts:** you. The person approves the plan, and any step the release
notes name as a person's step.

## Steps

1. **Read the release notes** of every version between `stack_version` and
   the new one, at the Monkeymaxxing Stack repository on GitHub. Note each step the notes
   name, such as a new setting, a new vault key, or a new Debian release.

2. **Install the new skill version** as the Monkeymaxxing Stack README says, and the new
   `set-up-single-server`, as the initial setup's
   [Answer two questions](../initial_setup/01_answer_two_questions.md),
   step 4, does.

3. **Compare the templates.** With a clone of the Monkeymaxxing Stack repository, compare
   the old commit with the new tag:
   `git diff STACK_COMMIT NEW_TAG -- skills/monkeymaxxing-stack/one_server/systems_repository_template`.
   For each changed file, carry the change into this repository. Keep the
   person's own values: every line the setup filled, each app, the
   schedules, and the alert settings.

   Also keep everything the person added from a recipe. The template never
   holds these, so a diff never asks you to remove them:

   - the `custom_recipes/` directory;
   - `custom_extensions:` in `monkeymaxxing_stack_checklist.yml`;
   - the files `mmwatchdog_checks/custom_*.yml`, and their names in
     `mmwatchdog_check_files` in `mmx_project_settings.yml` (carry a new
     core name into that list, and keep every `custom_*.yml` name);
   - `custom:` in `mmx_project_settings.yml`;
   - every custom fleet stage and role call between the
     `# --- Custom extensions (start) ---` and `# --- Custom extensions (end) ---`
     lines of `playbooks/one_server.yml`, and any role of the recipe in
     `roles/`.

   When a template change touches lines beside one of these markers, carry
   it by hand and keep the marker lines and the lines between them exactly
   as they are.

4. **Install new pinned programs on the laptop.** When `one_server_software`
   changed, install the new `mmx` and `doubleshell` releases as the
   initial setup's step 4 does.

5. **Show the plan, and ask.** List each change in one line in the person's
   words, with any downtime and any step for the person:

   > Monkeymaxxing Stack 0.2.0 has 3 changes for your system: a newer MMWatchdog, a check for a full disk earlier, and a new setting for the restore drill's time. Nothing goes down. Upgrade now?

   **Check:** the person said yes.

6. **Apply.** `mmx validate one_server`, then write the new `stack_version`
   and `stack_commit` into the checklist. Commit ("Upgrade to Monkeymaxxing Stack 0.2.0")
   and push. Run `mmx dryrun one_server` and `mmx run one_server`.

   **Check:** the run ends with no failed node, each app's public health
   URL answers `200`, and `mmwatchdog status` on `server01` shows no failed
   check.

7. **Tell the person** in one line what changed, and update the README.

## A new Debian release

A Stack version that moves to a new Debian release also moves Postgres to a
new major version. Its release notes give the steps, which build a new
`server01` with [Rebuild server01 on a new server](rebuild_server01_on_a_new_server.md)
and move the data the way the notes say. Never upgrade Debian in place on
`server01`.

## Why it works this way

**A copy, not a link.** Each system keeps its own copy of the template, so
a new skill version changes nothing until you and the person apply it.
