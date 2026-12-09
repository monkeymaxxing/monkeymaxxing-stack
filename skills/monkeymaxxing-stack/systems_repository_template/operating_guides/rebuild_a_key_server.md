# Rebuild a key server

**When to use this page:** the person's key server is lost or cannot be
recovered.

**What this page does:** a new key server takes the lost key server's place. It gets
the lost key server's WireGuard identity and production key back from the
recovery bundle, so every server lets it in with no change. Then the lost
key server is deleted at the provider.

**Which key server this page rebuilds:** the key server whose keys are in the recovery
bundle, `recovery_bundle.age`: the key server that made the bundle, at chapter 4
(set up your accounts and lock your key server) or with
[Make a new recovery passphrase](make_a_new_recovery_passphrase.md), or
the key server this page rebuilt from it. The bundle's item `key_server_name`
names it, and so does the newest commit that saved the bundle, which you
read in the laptop's clone:

```sh
# On the laptop, in ~/code/example_systems:
git log --format=%B -- recovery_bundle.age | grep -m1 '^The recovery bundle covers '
git log --format=%s | grep '^Rebuild .* as .* with the same keys$'
```

When the first command prints nothing, the bundle is older than that
line, and it names the key server that ran chapter 4, usually `key01`. Then
follow the second command's lines from the name you have: a line
`Rebuild key01 as key02 with the same keys` means `key02` holds
`key01`'s keys, so the bundle covers `key02`; repeat with `key02`.
Reason: earlier rebuilds left the bundle naming the lost key server, because
their step 18 did not change the name.
A key server the bundle does not cover has its own keys, which the bundle does
not hold. Such a lost key server is replaced with
[Add or remove a team member](add_or_remove_a_team_member.md): remove the
lost key server ("Leaving", steps 2 and 3), then add a new key server ("Joining").
**Check:** the lost key server is the key server these commands lead to.

**Who acts:**

- **The person** runs the commands that send three items from the recovery
  bundle straight to the new key server, unseen, makes one Cloudflare key, scans a new QR code, and
  confirms the old key server's ID at the provider.
- **The coding agent,** on the person's laptop, does everything else.

**Terms:** this page uses the Stack's terms, such as key server,
recovery bundle, phone code, key server review and link token.
[Technical terms](../talking_with_the_team.md#technical-terms) explains
each term.

**The examples** rebuild the lost key server `key01`, the key server the bundle
covers, at `10.20.9.1`, of the person `alex`, whose laptop is at
`10.20.10.1`, as `key02`. Use the name the bundle covers, the
inventory's real addresses, and the next unused key server name.

## Before you start

- **`util01` holds the team's main copy** of the systems repository. The
  new key server fetches `main` from it. When `util01` is lost too, rebuild the
  key server first, then follow
  [Rebuild the utility server util01](rebuild_the_utility_server_util01.md),
  and [post to the status page](post_to_the_status_page.md#when-the-key-server-is-also-lost)
  first.
- **The servers keep running** while the key server is missing.
- **The person needs the recovery passphrase,** in the team's password
  manager, and a login to the provider's and Cloudflare's websites. A
  passphrase that is lost while the key server still works gets replaced with
  [Make a new recovery passphrase](make_a_new_recovery_passphrase.md);
  without the key server, the bundle cannot be opened.

## Tell the person before you start

> Your key server is lost, so I build a new one, `key02`, and give it your old key server's keys back. Your servers keep running.
> You do five small things: open your recovery bundle with your recovery passphrase, paste three items from it,
> make one Cloudflare key, scan a new QR code with your phone, and confirm the old key server's number at your server provider.
> I tell you each one when it comes.

## Prepare on the laptop

1. **Use the laptop's clone,** `~/code/example_systems`. It is a starting
   copy only. The new key server fetches `main` from `util01` later, in step 15.
   **Check:** the clone holds `inventories/servers.yml`.
2. **Only when the laptop has no clone,** clone the backup at the Git host
   into `~/code/example_systems`, with the person's own Git login. First
   show the person the Git host's push activity, as
   ["The main copy and the backup at the Git host"](../AGENTS.md#the-main-copy-and-the-backup-at-the-git-host)
   says.
   **Check:** every push came from the person's own laptop login.

   EVERY PUSH MUST BE THE PERSON'S OWN. ANY OTHER PUSH IS A BREAK-IN.

3. **Get the provider key and the laptop tools ready,** as
   [chapter 3's "The provider account"](../initial_setup/03_make_your_server_account_and_your_key_server.md#the-provider-account)
   step 1 and step 3 say, with the provider's existing account and project.
   The person makes a new key there and types it into
   `~/example-setup/enter-the-hetzner-key`.
   **Check:** `~/example-setup/provider-key` exists, mode `0600`, and the
   list script answers.
4. **Rename the lost key server's entry** in `inventories/servers.yml`, from
   `key01` to `key02`, in `nodes` and in `groups.key_servers.nodes`.
   - Keep `private_ip`, `wireguard_public_key`, `person_unix_username`,
     `production_ssh_public_key` and the connection lines
     (`address: 127.0.0.1`, `ssh_user`, `connection`, `ssh_identity_file`,
     `ssh_known_hosts`).
   - Set `ssh_config: ssh/key02`.
   - Keep the laptop under `allowed_laptops`.

   NEVER ADD THE NEW KEY_SERVER BESIDE THE LOST KEY_SERVER'S ENTRY.

   Reason: the servers already trust that WireGuard key at that address,
   so the new key server reaches them with no server change. Two entries with
   one key would break every server's WireGuard settings.
   **Check:** step 7's diff.
5. **Change the key's comment** from `alex on key01` to `alex on key02`,
   in `production_ssh_public_key` and in `root_ssh_public_keys` in
   `mmx_project_settings.yml`. The key itself stays.
   **Check:** step 7's diff.
6. **Rename the SSH settings and drop the old host-key lines:**

   ```sh
   # On the laptop:
   git -C ~/code/example_systems mv ssh/key01 ssh/key02
   ```

   Then, with your edit tool, change `HostKeyAlias key01` to
   `HostKeyAlias key02` and `belongs to key01` to `belongs to key02` in
   `ssh/key02`, and delete the lines of `ssh/known_hosts` that start with
   `key01 ` or `10.20.9.1 `.

   Reason for a new name: the new key server makes new SSH host keys. Under a
   new name they get their own entries, and a host-key warning for
   `key01` keeps meaning what it should: a machine that is not that key server.
   **Check:** `git status` shows `ssh/key01` renamed to `ssh/key02`.
7. **Commit the rename on a branch,** `rebuild-key02`:

   ```sh
   # On the laptop, in ~/code/example_systems:
   git switch -c rebuild-key02
   git add inventories/servers.yml mmx_project_settings.yml ssh/key01 ssh/key02 ssh/known_hosts
   git commit -m "Rebuild key01 as key02 with the same keys"
   git show --stat HEAD
   ```

   **Check:** the commit changes only `inventories/servers.yml`,
   `mmx_project_settings.yml`, `ssh/known_hosts`, and the rename of
   `ssh/key01` to `ssh/key02`.

## Create the new key server

8. **Power off the old key server,** when the provider still lists it. The
   person does this at the provider's website, or you do it through the
   provider script with the person's yes.
   [Find the old key server at the provider](#find-the-old-key-server-at-the-provider)
   says how to tell which server it is.

   TWO KEY_SERVERS WITH ONE WIREGUARD KEY MUST NEVER RUN AT THE SAME TIME.

   **Check:** the listing shows the old key server's `power_state` as `stopped`,
   or no longer lists it.
9. **The person gives the new key server the lost key server's WireGuard key.** First the person
   loads `bundle_item`, as
   [Read an item from the recovery bundle](#read-an-item-from-the-recovery-bundle)
   says. Then the person runs this block in the same laptop terminal, as one
   command. It asks for the recovery passphrase, and shows no key:

   ```sh
   set +x
   umask 077
   # LAPTOP_WIREGUARD_PUBLIC_KEY: the laptop's wireguard_public_key under the key server's allowed_laptops.
   laptop_public_key='LAPTOP_WIREGUARD_PUBLIC_KEY'
   # Reuse the surviving laptop's PresharedKey from ~/.config/doubleshell/key01.conf,
   # or generate a fresh one for a replacement laptop:
   #   ~/.local/bin/doubleshell create-preshared-key > /tmp/key02-preshared-key
   sed -nE 's/^[[:space:]]*PresharedKey[[:space:]]*=[[:space:]]*([^[:space:]]+)[[:space:]]*$/\1/p' \
     ~/.config/doubleshell/key01.conf > /tmp/key02-preshared-key
   # jq reads the key server private key on stdin (`input`) and the laptop preshared key from the mode-0600 file,
   # so neither secret appears in a variable or process argv.
   bundle_item key_server_wireguard_private_key \
     jq -Rn --arg laptop_public_key "$laptop_public_key" --rawfile psk /tmp/key02-preshared-key \
     '{private_key:input, private_ip:"10.20.9.1",
       peers:[{public_key:$laptop_public_key, preshared_key:($psk | rtrimstr("\n")), allowed_ips:["10.20.10.1/32"]}]}' |
     ./server_management_scripts/render_server_first_boot > /tmp/key02-first-boot.yml
   ```

   **Check:** the block prints no error, and `/tmp/key02-first-boot.yml`
   is not empty.
10. **Create the new key server,** as
    [chapter 3's "Create key01 through WireGuard"](../initial_setup/03_make_your_server_account_and_your_key_server.md#create-key01-through-wireguard)
    step 2 says, from `/tmp/key02-first-boot.yml`, in a location
    different from production. The first-boot file is ready, so the
    step's `create-key01` script becomes `create-key02` without the key
    and render lines: `first_boot=/tmp/key02-first-boot.yml`, the `trap`
    line, which clears the file also after a refused request, the create
    command with `--server-name key02` and the lost key server's
    `wireguard_public_key`.
    Record the new public address as `key02.vars.public_ipv4_address`
    and the returned `id` as `key02.vars.provider_server_id` (at OVHcloud
    and Google Cloud, also the receipt's service or instance name as
    `key02.vars.provider_server_name`), and commit them on the branch.
    **Check:** the provider lists `key02`, `key02.vars.provider_server_id`
    holds its ID, and the first-boot file is empty.
11. **Write the laptop's way in,** as chapter 3's step 3 says, with
    `key02` in place of `key01` in every name: `~/.config/doubleshell/key02.conf`
    (mode `0600`, reading `PresharedKey` from `/tmp/key02-preshared-key`, then
    clearing and deleting `/tmp/key02-preshared-key`), the SSH
    entries `key02`, `key02-agent`, `key02-lock`,
    `key02-secrets` and `key02-update`, and
    `~/.ssh/key02_known_hosts`. Use the lost key server's
    `wireguard_public_key` and the new public address. Delete the
    `key01` entries and `~/.ssh/key01_known_hosts`. Then enroll the new
    host key, and add its lines to `ssh/known_hosts`, as step 3 does, and
    commit them on the branch.
    **Check:** `ssh -o StrictHostKeyChecking=accept-new root@key02 true`
    exits 0.

## Set up the new key server

12. **Copy the clone to the key server, with its history.** Unlike chapter 3,
    keep `.git`: the copy's commits tell the bootstrap that this key server
    joins the team's repository, so it starts no new one.

    ```sh
    # On the laptop, in ~/code/example_systems:
    COPYFILE_DISABLE=1 tar --exclude=./.mmx -cf - . |
      ssh root@key02 'mkdir -p /home/coding-agent/systems_repository && tar --warning=no-unknown-keyword -C /home/coding-agent/systems_repository -xf -'
    ```

    Then point the laptop's copy at the bootstrap connection, as chapter
    3's step 4 says, without committing it, and run the bootstrap:

    ```sh
    # On the laptop, in ~/code/example_systems:
    ~/.local/bin/mmx run key_server --var key_server_name=key02 --only-fleet-stages key_server --connection ssh_only
    ```

    **Check:** the run stops at `start_the_systems_repository`, saying
    that a key server that joins a team's repository gets the vault passphrase
    from the recovery bundle. That stop is expected: step 13 gives it.
13. **The person gives the key server its production key and the vault
    passphrase,** from the recovery bundle. Tell the person:

    > I'll give you a few commands for your laptop terminal, then a few for the key server.
    > Each laptop command asks for your recovery passphrase. Nothing secret shows on screen.

    The person runs every line of
    [Give a key server its keys from the recovery bundle](#give-a-key-server-its-keys-from-the-recovery-bundle).
    **Check:** the checks of that section.
14. **Run the bootstrap again,** the same command as step 12. Then move
    the provider key to the key server's API proxy, and delete the laptop file,
    as chapter 3's step 4 says.
    **Check:** the run prints `The key server is ready.` and a production public
    key equal to `production_ssh_public_key` in the inventory, apart from
    the comment. `ssh key02-agent true` logs in as `coding-agent`.
15. **Join the team's `main`, on the key server.** Run these as the coding
    agent, through `ssh key02-agent`:

    ```sh
    # This key server, as the coding agent, in ~/systems_repository:
    sudo -n update-this-key-servers-wireguard-peers
    git switch main
    git remote remove origin 2>/dev/null  # the laptop clone's origin, copied in step 12
    git remote add origin root@10.20.0.1:/var/lib/systems_repository.git
    git fetch origin && git reset --hard origin/main && git branch --set-upstream-to=origin/main main
    sudo -n update-this-key-servers-wireguard-peers
    ```

    The first peers command gives the key server its server peers, `util01`
    included, from the copy. `util01` lets the key server in because the
    restored production key is in `root_ssh_public_keys`.
    **Check:** each peers command prints the commit it used and its
    peers, or "No change", and `git status` says `main` is up to date
    with `origin/main`.
16. **Publish the branch `rebuild-key02`,** as
    [Making a change](../AGENTS.md#making-a-change) says. The branch is on
    the key server already, so skip the push to the key server:
    `ssh key02-agent publish-branch-to-main rebuild-key02`. On a conflict, `main`
    changed the same lines since the laptop's clone: tell the person, and
    make the change of steps 4 to 6 again on a new branch from `main`.
    **Check:** the publishing step names the commits it published.
17. **The person makes the key server's Cloudflare key.** Tell the person:

    > Please type `ssh -t key02 set-up-outside-services cloudflare` in your terminal.
    > It prints a link. Open it, press  Review token,  then  Create token,  and paste the token.

    The command makes the new key server's Cloudflare token and status-page
    posting key, and deletes the lost key server's tokens, which have the same
    names. It deletes the link token when it ends.
    **Check:** the command says "Deleted the earlier token" for each of the
    lost key server's tokens, and "Deleted the link token at Cloudflare." at its
    end. A deletion that failed says "Delete it by hand", with the link:
    the person deletes the token there.
18. **Lock the key server.** First the person makes the new phone code. Tell the
    person:

    > Please type this in your terminal, and scan the QR code with your phone:
    >
    > `ssh -t key02 'sudo -n set-up-the-phone-code --emergency-codes-to ~/phone-code-emergency-codes'`

    Then the person saves two items in the recovery bundle, as
    [Change an item in the recovery bundle](#change-an-item-in-the-recovery-bundle)
    says, with these two lines in place of its one `mmx secrets set` line,
    and with `~/phone-code-emergency-codes` as its FILE:

    ```sh
    mmx secrets set --vault recovery_bundle.age --replace phone_code_emergency_codes < ~/phone-code-emergency-codes
    printf 'key02' | mmx secrets set --vault recovery_bundle.age --replace key_server_name
    ```

    Reason for the name: the bundle now covers `key02`, and the next lost
    key server or phone finds that key server by this name. When you commit the
    bundle, the message ends with the line
    `The recovery bundle covers key02.`
    Then you run the lock stage from the laptop:

    ```sh
    # On the laptop, in ~/code/example_systems:
    ~/.local/bin/mmx run key_server --var key_server_name=key02 --only-fleet-stages lock --connection ssh_only
    ```

    Then move the laptop's copy aside, and clone the key server's checkout in its
    place, as chapter 4's step 1 says:
    `mkdir -p ~/example-setup && mv ~/code/example_systems ~/example-setup/key_server_bootstrap_copy` and
    `git clone key02-agent:systems_repository ~/code/example_systems`.
    Step 23 removes `~/example-setup` after the rest of the checks pass.
    **Check:** `set-up-the-phone-code` said "Your phone code is ready.",
    `ssh root@key02 true` is refused, and `ssh key02-agent true` still
    works.
19. **Save the new key server's place on every server:** run `every_server` on
    `util01`, as step 6 of
    [Making a change](../AGENTS.md#making-a-change) says. It saves the new
    key server's public address in every server's WireGuard peers. While
    `util01` is down, use the key server's own button:
    `sudo -n -u servers-mmx run-mmx-on-the-servers run every_server --connection ssh_only`.
    **Check:** the run ends without failed work.
20. **Join monitoring.** If this rebuild used a replacement laptop with a
    fresh laptop preshared key (such as after a lost or stolen laptop), first
    merge `/etc/key-server/wireguard-laptop-psks.json` into
    `key_server_laptop_wireguard_preshared_keys` in `secrets_vault.age`
    (and remove the old laptop's public key entry) on `key02`, then publish
    `secrets_vault.age`:

    ```sh
    # On key02, as the person (only when the laptop changed; never runs mmx as root).
    # Replace OLD_LAPTOP_PUB with the lost laptop's key, or omit del(...).
    work=$(mktemp -d) && (
      set -euo pipefail
      umask 077
      cd "$work"
      cp /home/coding-agent/systems_repository/secrets_vault.age .
      sudo install -o "$USER" -m 0600 /etc/key-server/vault-passphrase "$work/vault-passphrase"
      sudo install -o "$USER" -m 0600 /etc/key-server/wireguard-laptop-psks.json "$work/laptop-psks.json"
      MMX_VAULT_PASSWORD_FILE="$work/vault-passphrase" mmx secrets pipe-to --vault secrets_vault.age key_server_laptop_wireguard_preshared_keys -- sh -c 'cat > "$1"' _ "$work/vault.json"
      jq -s '(.[0] * .[1]) | del(."OLD_LAPTOP_PUB")' "$work/vault.json" "$work/laptop-psks.json" > "$work/merged.json"
      MMX_VAULT_PASSWORD_FILE="$work/vault-passphrase" mmx secrets set --vault secrets_vault.age --replace key_server_laptop_wireguard_preshared_keys < "$work/merged.json"
      sudo install -o coding-agent -g coding-agent -m 0644 secrets_vault.age /home/coding-agent/systems_repository/
    ) && rm -rf "$work"
    ```

    Once `util01` runs (and any vault update above is published), the person types
    `ssh key02-update` and a phone code. The update prints a one-line summary
    and applies the key server playbook, which adds the key server to MMWatchdog.
    **Check:** the key server appears in the MMWatchdog fleet.

**Verify the new key server:**

- A new `ssh key02` login asks for a phone code, and a fresh code works.
- `ssh key02-agent 'cd systems_repository && ssh -F ssh/config root@10.20.1.1 true'`
  reaches `app001`.
- The API proxy answers: the provider's list script through
  `http://127.0.0.1:8081/` lists the servers.
- `ssh-keygen -y -f ~/.ssh/production_key`, run by the person on the key server,
  prints the key in `/etc/key-server/production_key.pub`.
- The key server appears in the MMWatchdog fleet.

## Update every other key server

21. **Each teammate runs a key server update:** `ssh key03-update` on their
    laptop, with their own key server name, and a phone code.
    Reason: each key server's lock-out button uses the SSH settings files of
    that key server's last key server update. Until then, that button refuses with
    "nodes.key02.ssh_config in the inventory is ssh/key02, which is not
    one of the SSH settings files of your last key server review … Nothing
    changed.".
    **Check:** each teammate's coding agent names the change the update
    applies: the new key server's SSH settings file, `ssh/key02`, and its comment
    in `root_ssh_public_keys`.

## Clean up and record

22. **Delete the old key server.** Find its provider ID, as
    [Find the old key server at the provider](#find-the-old-key-server-at-the-provider)
    says, and the person confirms the ID. Then run
    `./server_management_scripts/destroy_a_server_at_the_provider --server-id ID`
    on the key server, through the API proxy. Skip this step when the listing no
    longer shows the old key server.
    **Check:** a new listing no longer shows the ID.
23. **Clean the laptop,** as chapter 4's step 10 says:
    `rm -rf ~/example-setup`, and any saved login of the provider's tool.
    **Check:** `~/example-setup` is gone.
24. **Push the backup** at the Git host, as
    ["The main copy and the backup at the Git host"](../AGENTS.md#the-main-copy-and-the-backup-at-the-git-host)
    says.
    **Check:** `git ls-remote backup main` shows the same commit as
    `main` in the clone.
25. **Record the rebuild** in `key_server_recovery`, in
    `monkeymaxxing_stack_checklist.yml`, and publish it.
    **Check:** none, because the record is the last step.

## If something is different

- **The old key server cannot be powered off** in step 8: stop until it is off.
  Reason: two key servers with one WireGuard key must never run at the same time.
- **The bootstrap does not stop in step 12, but starts a new repository:**
  the copy had no `.git`. Stop. Delete the new key server at the provider and
  start again at step 9.
- **The bootstrap's key in step 14 differs from the inventory's key:**
  step 13's first part did not take. Do that part again, then run the
  bootstrap again.

## Read an item from the recovery bundle

The recovery bundle, `recovery_bundle.age`, is in the systems repository.
The recovery passphrase opens it. The person uses it in their own laptop
terminal; you never see it.

First the person loads `bundle_item` and `with_recovery_passphrase`, two
small shell commands, in their laptop terminal:

```sh
# On the laptop, in your own terminal:
cd ~/code/example_systems
# with_recovery_passphrase COMMAND [ARGUMENT ...]: asks for the recovery passphrase, unseen, and runs COMMAND with it.
# Spaces at the ends go. When the bundle in this folder refuses the passphrase as typed, a run of spaces counts as one:
# a copy saved with two spaces between words still opens a bundle made with one, and the bundle made with two still opens.
with_recovery_passphrase() {
  local passphrase
  printf 'Recovery passphrase (hidden): ' >&2
  read -rs passphrase && printf '\n' >&2
  MMX_VAULT_PASSWORD=$passphrase ~/.local/bin/mmx secrets list-keys --vault recovery_bundle.age >/dev/null 2>&1 ||
    passphrase=$(printf '%s' "$passphrase" | tr -s ' ')
  MMX_VAULT_PASSWORD=$passphrase "$@"
}
# bundle_item KEY COMMAND [ARGUMENT ...]: sends the item KEY to COMMAND's standard input.
# `mmx secrets pipe-to` only reads the bundle, so the file stays unchanged.
bundle_item() {
  local key=$1
  shift
  with_recovery_passphrase ~/.local/bin/mmx secrets pipe-to --vault recovery_bundle.age "$key" -- "$@"
}
```

Then `bundle_item KEY COMMAND ...` asks for the recovery passphrase and
sends only that item to the command's input, such as
`bundle_item mmx_vault_passphrase ssh key02 'umask 077 && cat > ~/vault-passphrase'`.
The command must save or use its input and never print it: never `cat`,
`echo` or `tee`. The steps send each item straight where it goes, so
nothing secret shows. The person never sees the rest of the bundle and
never edits a file.

To read one item on the screen, the person runs
`with_recovery_passphrase ~/.local/bin/mmx secrets show --vault recovery_bundle.age KEY`
in the terminal (the emergency codes are the case that needs it).
`show` prints only to a terminal, so run by a coding agent it fails.

**Check:** the command ran, and `git status` shows no change to
`recovery_bundle.age`.

The bundle holds the vault passphrase (`mmx_vault_passphrase`), the
production private key (`production_ssh_private_key`), the key server's
WireGuard private key (`key_server_wireguard_private_key`), the servers' shared
root console password, the phone code's emergency codes
(`phone_code_emergency_codes`), and the provider, Cloudflare and Backblaze
credentials. A copy is in the locked backup bucket at Backblaze. Use that
copy only when no clone of the systems repository is left.

## Give a key server its keys from the recovery bundle

The person sends each key from the bundle on the laptop straight into a
file on the key server. Nobody sees a key, and nobody edits a file.
Before the lock, `ssh key02` needs no phone code.

**On the laptop,** in the person's own terminal, after loading
`bundle_item` as [Read an item from the recovery bundle](#read-an-item-from-the-recovery-bundle)
says. Each command asks for the recovery passphrase.

```sh
# On the laptop, in your own terminal:
# The production key: only for a rebuilt key server. A new teammate's key server keeps the key its bootstrap made.
bundle_item production_ssh_private_key ssh key02 'umask 077 && cat > ~/.ssh/production_key'
# The vault passphrase: for every key server.
bundle_item mmx_vault_passphrase ssh key02 'umask 077 && cat > ~/vault-passphrase'
```

**On the key server,** in the person's own terminal (`ssh key02`):

```sh
# On the key server, as the person. The first three lines only for a rebuilt key server:
ssh-keygen -y -f ~/.ssh/production_key > ~/.ssh/production_key.pub
sudo install -o root -g root -m 0644 ~/.ssh/production_key.pub /etc/key-server/production_key.pub
sudo systemctl restart key-server-ssh-agent key-server-ssh-agent-relay
# For every key server:
cat ~/vault-passphrase | sudo install -o root -g servers-mmx -m 0640 /dev/stdin /etc/key-server/vault-passphrase
rm ~/vault-passphrase
```

**Check:** for a rebuilt key server, `ssh-keygen -l -f /etc/key-server/production_key.pub`
prints the fingerprint of the inventory's `production_ssh_public_key`.
For every key server, `sudo -n -u servers-mmx run-mmx-on-the-servers secrets list-keys`,
run by the coding agent after the bootstrap, lists key names and no error.

## Change an item in the recovery bundle

The person changes the bundle in their own key server login, `ssh key02` and a
phone code, on a copy in a folder of their own. Then you publish the
changed file.

```sh
# On the key server, as the person. KEY: the item's name, such as phone_code_emergency_codes.
# FILE: the file that holds the new value, such as ~/phone-code-emergency-codes.
work=$(mktemp -d) && cd "$work"
cp /home/coding-agent/systems_repository/recovery_bundle.age .
# Type the recovery passphrase, then press Enter. It does not show.
# When the bundle refuses it as typed, a run of spaces counts as one, so a copy saved with two spaces between words still opens the bundle.
read -rs MMX_VAULT_PASSWORD && export MMX_VAULT_PASSWORD
mmx secrets list-keys --vault recovery_bundle.age >/dev/null 2>&1 || export MMX_VAULT_PASSWORD=$(printf '%s' "$MMX_VAULT_PASSWORD" | tr -s ' ')
mmx secrets set --vault recovery_bundle.age --replace KEY < FILE
sudo install -o coding-agent -g coding-agent -m 0644 recovery_bundle.age /home/coding-agent/systems_repository/recovery_bundle.age
cd && rm -r "$work" FILE && unset MMX_VAULT_PASSWORD
```

Then commit `recovery_bundle.age` in the key server's checkout and publish it,
as [Making a change](../AGENTS.md#making-a-change) says.
The copy in the locked backup bucket keeps the older items. That is
fine: the copy in the systems repository is the current one.

**Check:** the publishing step names the commit, and
[Read an item from the recovery bundle](#read-an-item-from-the-recovery-bundle)
shows the new value.

## Find the old key server at the provider

The old key server's ID is the `provider_server_id` that `inventories/servers.yml`
held under `key01` before this rebuild. Check it against the provider
listing, which gives each server's `id`, `name`, `public_ipv4_address` and
`power_state`: the old key server is the server with the lost key server's
`public_ipv4_address`. The new key server's API proxy refuses a request other than
GET that names the new key server's own ID, never the old key server's.

## How the rebuild restores the key server

The recovery bundle restores the key server's identities: its WireGuard key and
its production key. So the servers and `util01` let the new key server in as
before, and need no change. MMX restores the key server's software and settings.
The key server's root-only key for its own runs is made new on the new key server, and
never enters the coding agent's socket.
