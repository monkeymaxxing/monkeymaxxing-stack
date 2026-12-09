# Recover from a lost phone

**When to use this page:** the phone that gets the alerts and shows the
key server's phone code is lost, stolen, or stops working.

**What this page does:** the alerts reach the person's new phone again, and
a new phone code replaces the old phone's codes for logging in to the key server.

**Who acts:** the person does the steps on the new phone, at websites, and
in their own terminals on the laptop and the key server. The coding agent, on the
laptop, says what comes next and what to look for. The coding agent never
reads the phone code's secret or an emergency code.

**Terms:** this page uses the Stack's terms, such as phone code, emergency
code, recovery bundle, key server, MMHotline, and SOS.
[Technical terms](../talking_with_the_team.md#technical-terms) explains
each term. Pushover is the push app that puts the alerts on the phone.

## Tell the person before you start

> First we install Pushover on your new phone and remove the old phone from Pushover.
> Next, you log in to your key server with an emergency code and make a new phone code, which stops the old phone's codes from working even if someone else has it.
> Once access to your key server is back, I send a quiet test alert and a targeted test SOS to your new phone so we know urgent alerts wake it.

## Before you start

- **The new phone is in the person's hands.** The steps install Pushover
  and an authenticator app on it.
- **The person can open the team's password manager.** It holds the
  Pushover login and the recovery passphrase. The recovery passphrase
  opens the recovery bundle, which holds the key server's emergency codes.
- **Your own key server login is closed too.** You reach the key server through
  `key01-agent`, which needs a phone code. Until the new phone code works,
  you cannot reach `util01` from the key server; the alert tests therefore run
  right after the new phone code is working.

## Put Pushover on the new phone

1. **Install Pushover on the new phone and sign in** with the person's
   Pushover account, whose login is in the team's password manager.
   **Check:** the phone appears in the Pushover app signed in to the
   person's account; the test alerts in
   [Test that alerts reach the new phone](#test-that-alerts-reach-the-new-phone)
   prove delivery.
2. **Allow alerts to sound in Silent Mode** (Critical Alerts on iOS), as
   [chapter 8 (check that alerts reach your phone and backups restore)](../initial_setup/08_check_that_alerts_reach_your_phone_and_backups_restore.md#part-2-phone-alerts)
   describes for the first phone.
   **Check:** the targeted test SOS in
   [Test that alerts reach the new phone](#test-that-alerts-reach-the-new-phone)
   rings the phone in Silent Mode.
3. **When the old phone may be in someone else's hands, delete the old
   phone from Pushover.** The person signs in at
   [pushover.net](https://pushover.net/), finds the old phone in the
   account's list of devices, and deletes it.
   Reason: alerts name the servers and the faults, and a deleted device
   receives no more alerts.
   **Check:** the account's list of devices no longer shows the old phone.

## Log in to the key server without the old phone

1. **Find an emergency code.** Each code works once, in place of a phone
   code.
   - For the key server the recovery bundle covers, usually `key01`: the codes
     are in the bundle, as `phone_code_emergency_codes`.
     "Which key server this page rebuilds" in
     [Rebuild a key server](rebuild_a_key_server.md) says how to find
     that key server's name. The person prints them in their own
     terminal with `with_recovery_passphrase ~/.local/bin/mmx secrets show --vault recovery_bundle.age phone_code_emergency_codes`,
     in the systems repository, after loading `with_recovery_passphrase` as
     [Read an item from the recovery bundle](rebuild_a_key_server.md#read-an-item-from-the-recovery-bundle)
     says.
   - For any other key server, such as `key02`: the codes are in the team's
     password manager, as "key02 phone code emergency codes".

   **Check:** the person has one unused code.
2. **Log in with it.** Tell the person:

   > Please type `ssh key01` in your terminal. At the code prompt, type one emergency code.

   **Check:** `ssh key01` ends at the person's prompt on the key server. A wrong
   code counts toward the lockout in
   [If something is different](#if-something-is-different).

When no emergency code works, follow
[Rebuild a key server](rebuild_a_key_server.md). The servers keep
running meanwhile.

## Make a new phone code

The person works in the key server login from
[Log in to the key server without the old phone](#log-in-to-the-key-server-without-the-old-phone).
Keep that login open until step 4.

1. **Move the old phone code aside and make a new one:**

   ```sh
   # On the key server, as the person:
   sudo mv /etc/key-server/phone-code /etc/key-server/phone-code.lost
   sudo set-up-the-phone-code --emergency-codes-to ~/phone-code-emergency-codes
   ```

   THE KEY_SERVER OPENS WITH THE LAPTOP KEY ALONE UNTIL THE NEW CODE MATCHES. DO BOTH LINES AT ONCE.

   **Check:** `set-up-the-phone-code` shows a QR code. If it says the phone
   code is already set up, the `mv` did not work: run the `mv` again.
2. **Scan the QR code with the new phone, and type the 6 digits it
   shows.**
   **Check:** the command says "Your phone code is ready." After "That code
   did not match", type the phone's next code. The command asks until one
   matches.
3. **Save the new emergency codes.**
   - For the key server the recovery bundle covers, in the bundle: the person follows
     [Change an item in the recovery bundle](rebuild_a_key_server.md#change-an-item-in-the-recovery-bundle)
     with `phone_code_emergency_codes` and the file
     `~/phone-code-emergency-codes`, and you publish the bundle once your
     login works again (step 5).
   - For any other key server: the person replaces the password manager's
     entry "key02 phone code emergency codes" with the file's codes, then
     deletes the file: `rm ~/phone-code-emergency-codes`.

   **Check:** `ls ~/phone-code-emergency-codes` says the file does not
   exist.
4. **Log in a second time.** Keep the first login open. In a second laptop
   terminal, the person types `ssh key01` and a code from the new phone.
   **Check:** the second login works. Each code works once, so after a
   failed login wait for the phone's next code.
5. **Open your own login again.** Ask the person for one code in the chat,
   as "Your login on the key server" in
   [`AGENTS.md`](../AGENTS.md#your-login-on-the-key-server) says.

   WAIT FOR A NEW CODE. THE CODE FROM STEP 4 WORKS ONLY ONCE.

   For the key server the recovery bundle covers, commit `recovery_bundle.age` in the key server's checkout
   and publish it, as [Making a change](../AGENTS.md#making-a-change) says.
   **Check:** `~/code/example_systems/ssh/open-the-key-server-login --check` says the login is open, and the
   publishing step names the bundle's commit.
6. **Remove the old phone code:**

   ```sh
   # On the key server, as the person:
   sudo rm /etc/key-server/phone-code.lost
   ```

   **Check:** `sudo ls /etc/key-server/phone-code.lost` says the file
   does not exist.
7. **If the authenticator app on the new phone holds an old key server entry,**
   delete it.
   **Check:** the app shows only the new key server entry.

## Test that alerts reach the new phone

Now that key server access and `key01-agent` work again, verify that alerts reach
the new phone from `util01`.

1. **Send a quiet test alert to the new phone.** **Warn the person first:**
   the test is a quiet Pushover notification, "MMHotline can reach this
   phone". It needs no acknowledgement; nothing is wrong. On `util01`, run
   `sudo mmhotline contact-methods send-test --contact-method-id ID`, with
   the ID from `sudo mmhotline contact-methods list`.
   **Check:** the new phone shows the notification. `contact-methods list`
   saying "accepted" does not prove that the phone received it. Step 2's
   test SOS proves that the phone wakes the person.
2. **Send a targeted test SOS to this person** with the new phone in Silent
   Mode, as step 10 of
   [chapter 8 (check that alerts reach your phone and backups restore)](../initial_setup/08_check_that_alerts_reach_your_phone_and_backups_restore.md#part-2-phone-alerts)
   describes:

   ```sh
   # On the laptop. EMAIL: the person's sign-in address in people.
   ssh key01-agent 'cd systems_repository && ssh -F ssh/config root@10.20.0.1 mmhotline incidents send-test-sos --sign-in-email-address EMAIL --json'
   ```

   MMHotline wakes only that person's phone, whether or not that person is
   on call now, waits up to 10 minutes for acknowledgement, and closes the
   test itself after the claim (there is nothing to resolve manually).
   **Warn the person first** that the phone will ring in Silent Mode with
   "Test of the alerts. Nothing is wrong: acknowledge this." and ask them
   to press Acknowledge in Pushover.
   **Check:** the phone rings in Silent Mode, the person acknowledges it in
   Pushover, and `send-test-sos` exits 0.

## Record

1. **Record in `key_server_recovery` in the checklist,
   `monkeymaxxing_stack_checklist.yml`:** the date, that
   the test alert and test SOS reached the new phone, that the new phone
   code logged in, and whether the old phone was removed from Pushover.
   Publish it, as [Making a change](../AGENTS.md#making-a-change) says.
   **Check:** none, because the record is the last step.

## If something is different

- **If the new phone is of another kind,** such as Android after an
  iPhone, the new phone needs its own Pushover licence after the free
  trial.
- **If the quiet test alert never arrives on the new phone:** check that
  the new phone is signed in to the team's Pushover account, with the login
  from the password manager. Then the person removes their
  Pushover contact method on its card on MMHotline's Contact methods page,
  and adds it again there as chapter 8, step 9 shows, and you send the
  test again.
  Reason: the contact method holds the Pushover user key, and a new
  contact method makes MMHotline send to the account as it is now.
- **If the key server locks the laptop out:** 5 wrong codes within ten minutes
  lock the laptop out of the key server for 5 minutes, and a wrong emergency code
  counts as a wrong code. The numbers are `phone_code_lockout.wrong_codes_before_lockout`
  and `phone_code_lockout.lockout_minutes` in `mmx_project_settings.yml`,
  5 and 5 in the template. Wait until the lockout ends, then try again.
- **If `set-up-the-phone-code` fails after the `mv`:** no phone-code file
  exists, so the key server opens with the laptop key alone, and a key server review
  stops with "This key server is locked, but its phone code … is missing". Run
  `sudo set-up-the-phone-code --emergency-codes-to ~/phone-code-emergency-codes`
  again at once, in the open login.
- **If no way into the key server works,** follow
  [Rebuild a key server](rebuild_a_key_server.md).

## How the alerts reach the new phone

Nothing changes in the vault. Pushover sends to
the person's account, by the person's Pushover user key, and from the
account to each phone signed in to the account. MMHotline's contact method
holds the person's user key, and the Pushover group holds the account, so
the new phone receives the alerts once the new phone is signed in.
