# Recover from a lost or stolen laptop

**When to use this page:** a laptop is lost, stolen, or suspected of
leaking the key-server-login keys. The same steps fit a compromised laptop, where
a program that you do not trust ran as the person and may have copied the
files in the home directory.

**What this page does:** a replacement key server, built from a trusted
new laptop, takes the old key server's place, and the old key server is deleted, so the
stolen laptop's keys reach no key server. The credentials that the laptop held
are replaced too.

**Who acts:** the person works on the new laptop, at websites, and in the
password manager. The coding agent, on the new laptop, does the work that
[Rebuild a key server](rebuild_a_key_server.md) gives it.

**Terms:** this page uses the Stack's terms, such as key server, phone
code, and personal provider token. [Technical terms](../talking_with_the_team.md#technical-terms)
explains each term.

## Before you start

- **Work from a clean laptop:** a new laptop, or this laptop after the
  laptop's operating system is reinstalled. Reason: on a compromised
  laptop, the untrusted program may still be running.
- **Build a replacement key server from a trusted new laptop.** Do not enroll the
  new laptop on the old key server and keep the old key server.
  Reason: deleting the old key server revokes the stolen laptop's entire door
  without needing access through the stolen laptop.
  [Why a replacement key server, not a wait](#why-a-replacement-key-server-not-a-wait)
  explains why waiting is not enough.
- **The person can open the team's password manager.** It holds the
  recovery passphrase, which opens the recovery bundle: the old key server's
  production SSH key, key server WireGuard key and vault passphrase.
- **The stolen laptop's own key server login may still be open.** Your shared
  login, `key01-agent`, stays open for up to one unused hour, and ten
  hours at most. Build the replacement and delete the old key server without
  waiting.

## Steps

1. **Create fresh key-server-only login keys on the new laptop:** SSH, WireGuard,
   and an independent laptop WireGuard preshared key (`doubleshell create-preshared-key`), as
   [chapter 3 (make your server account and your key server)](../initial_setup/03_make_your_server_account_and_your_key_server.md)
   describes. Never restore the stolen laptop's key-server-login private keys or preshared key.
   **Check:** chapter 3's commands print the new public keys and write the new
   laptop preshared key with mode `0600`. The new public keys go into the
   replacement key server's `allowed_laptops` in step 2.
2. **Make a new personal provider token** at the provider's website, with
   the same permissions as in chapter 3. Do this before the rebuild, so
   the rebuild uses the new token, not the old one.
   Reason: the laptop held the old token during setup, in
   `~/example-setup/provider-key` and, at some providers, the provider's
   command-line tool, and a backup of the laptop can still hold the old
   token. The old token creates and deletes servers
   without a key server or a phone code.
   **Check:** the provider's website shows the new token.
3. **Build the replacement key server:** for the key server the recovery bundle
   covers, whose keys are in the bundle, follow
   [Rebuild a key server](rebuild_a_key_server.md). "Which key server this
   page rebuilds" there says how to find that key server's name. For any other
   key server, add a new key server, as "Joining" in
   [Add or remove a team member](add_or_remove_a_team_member.md#joining)
   says, and remove the old one, as "Leaving" steps 2 and 3 say. Use the next key server
   name, such as `key02` when the team's only key server was `key01`. The next
   key server name takes the next number above every key server number the team has
   used, never a lost key server's name, by the same rule as a new server in a pool
   ([Server names and private addresses](../AGENTS.md#server-names-and-private-addresses))
   and as step 6 of Rebuild a key server explains. In Rebuild a
   key server:
   - the person types the new personal provider token from step 2 into the
     laptop key command (step 3), and step 14 moves it to the key server;
   - the old key server's production SSH key, key server WireGuard key and vault
     passphrase come from the recovery bundle;
   - the replacement key server's `allowed_laptops` contains only the new
     laptop's keys, and step 20 merges the new laptop's preshared key into
     `key_server_laptop_wireguard_preshared_keys` in `secrets_vault.age`
     and removes the stolen laptop's entry before `ssh key02-update`;
   - power off the old key server before activating the restored WireGuard
     identity on the replacement key server;
   - step 22 deletes the old key server by the old
     key server's verified provider ID, and a fresh provider listing confirms
     that the old key server is gone. The stolen laptop's keys reach no existing
     key server after deletion.

   **Check:** the checks of Rebuild a key server.
4. **Verify the replacement key server:** a fresh phone-code login and
   production access from the replacement key server.
   **Check:** both work. Rebuild a key server lists the checks.
5. **Revoke and replace the stolen laptop's other credentials:** the app
   Git credential, registry publishing token, coding-agent login, and
   staging test token, where present.
   **Check:** each service's credentials page lists only the new
   credential. The pages are the Git host's list of keys and tokens (at
   GitHub, `https://github.com/settings/keys` and
   `https://github.com/settings/tokens`), the registry's tokens page, the
   coding agent provider's sessions or keys page, and the staging test
   token where the app keeps it.
6. **Delete the old personal provider token** at the provider's website.
   **Check:** the provider's token list shows only the new token.
7. **Review app releases and systems Git history** for unexpected changes.
   Run `git log` on the systems repository's `main`, and on the app's
   repository, from the earliest date the compromise could have started.
   Read each commit that the team's coding agents and `util01` did not
   make. For a commit nobody knows, `util01`'s journal names the key that
   pushed it, as
   [An unknown commit in the systems repository](respond_to_a_break_in.md#an-unknown-commit-in-the-systems-repository)
   says. Also compare the registry's list of image
   tags, on the registry's package page that the person opens signed in,
   or with `gh` when it is signed in, with `deployed_image_tags` in
   `inventories/servers.yml`.
   **Check:** every commit and image tag is known. Each unknown commit or
   tag goes to the person before anything else, as
   [Respond to a break-in](respond_to_a_break_in.md) says.
8. **Clean the new laptop,** as chapter 4 (set up your accounts and lock
   your key server)'s step 10 says: remove `~/example-setup` and any
   saved login of the provider's tool.
   **Check:** `~/example-setup` is gone, `ssh root@key02 true` is refused,
   and `ssh key02-agent true` works.
9. **Record the tested result in `key_server_recovery`,** in the
   checklist, `monkeymaxxing_stack_checklist.yml`.
   **Check:** none, because the record is the last step.

## If something is different

- **If evidence shows use through an open key server session,** rotate
  production secrets ([Rotate a secret](rotate_a_secret.md)).
- **If the laptop was compromised rather than lost,** do every step from a
  clean laptop, as [Before you start](#before-you-start) says.
- **If the program could have read the person's password manager** (a
  browser extension or desktop app that was unlocked on that laptop),
  the person changes the password manager's master password from the
  clean laptop.

## Why a replacement key server, not a wait

The phone code protects the old key server until the old key server is deleted. But a
thief can trigger the lockout again each time the lockout ends
(`phone_code_lockout.lockout_minutes` in `mmx_project_settings.yml`,
5 minutes in the template). The lockout also stops the person's own laptop
for that time. Waiting for a lockout is not recovery from stolen keys.

## Which keys change

Production SSH public keys stay unchanged when the key server's production
identity was restored. A lost laptop does not require rotating every
production key merely because the laptop's key-server-login key was stolen.
The personal provider token is the exception, because the laptop held the
personal provider token during setup (step 2).
