package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The recovery bundle holds every secret a lost key server cannot be rebuilt
// without, in one MMX vault file of its own, recovery_bundle.age in the
// systems repository, encrypted with an eight-word recovery passphrase that
// only the person's password manager keeps. A copy goes into the locked
// backup bucket at Backblaze, so the bundle outlives the Git host too. The
// phone code's secret stays out: the emergency codes replace a lost phone.
//
// The setup's account commands open the bundle on first use and copy each
// item into it the moment they make it, because some items exist nowhere
// else the key server can read again, such as the backups' passphrase. lock-the-key-server
// adds the items only the person may see, checks that the bundle holds every
// item, and saves it.

const recoveryBundleFile = "recovery_bundle.age"

// The bundle's keys.
const (
	bundleVaultPassphrase          = "mmx_vault_passphrase"
	bundleProductionKey            = "production_ssh_private_key"
	bundleWireGuardKey             = "key_server_wireguard_private_key"
	bundleProviderCredential       = "server_provider_api_credential"
	bundleCloudflareKeyServerToken = "cloudflare_key_server_api_token"
	bundleStagingAccessClientID    = "staging_access_client_id"
	bundleStagingAccessSecret      = "staging_access_client_secret"
	bundleConsolePassword          = "shared_root_console_password"
	bundlePhoneCodeEmergencyCode   = "phone_code_emergency_codes"
	// bundleKeyServerName names the key server whose SSH and WireGuard keys the
	// bundle holds: the key server that made it, which a rebuild gives back.
	bundleKeyServerName = "key_server_name"
)

// recoveryBundleKeyServerNote is the results file's note that names the key server
// the published bundle covers.
const recoveryBundleKeyServerNote = "recovery_bundle_key_server_name"

// bundleCoversLine names the key server a bundle made here covers, for the
// commit that saves it, so a coding agent finds the name without the
// passphrase.
func (e *environment) bundleCoversLine() string {
	return "The recovery bundle covers " + e.keyServerName + "."
}

// copiedIntoTheBundle are the vault keys the recovery bundle keeps a copy
// of, because the key server keeps them nowhere else readable: the backups'
// passphrase, without which no backup can be read, and the restore drill's
// read-only Backblaze key, which reads every backup. Each value goes into
// the bundle when the vault saves it.
var copiedIntoTheBundle = map[string]bool{
	"pgbackrest_repository_cipher_passphrase": true,
	"pgbackrest_b2_read_only_key_id":          true,
	"pgbackrest_b2_read_only_application_key": true,
}

// madeBy names the command that makes each bundle item, for a refusal that
// lists the missing ones.
var madeBy = map[string]string{
	"pgbackrest_repository_cipher_passphrase": "from-the-coding-agent random-secrets",
	"pgbackrest_b2_read_only_key_id":          "backblaze",
	"pgbackrest_b2_read_only_application_key": "backblaze",
	bundleCloudflareKeyServerToken:            "cloudflare",
	bundleStagingAccessClientID:               "cloudflare",
	bundleStagingAccessSecret:                 "cloudflare",
}

// The key server's files the bundle copies. The key server role makes each.
const keyServerWireGuardPrivateKeyFile = "/etc/wireguard/wg0.private_key"

// backupWriteKeyFile keeps the database backups' write key from the
// backblaze command until lock-the-key-server has uploaded the bundle's copy with
// it, so the person never gives the Backblaze master key twice. root:root
// 0600; lock-the-key-server deletes it after the upload.
const backupWriteKeyFile = "/var/lib/monkeymaxxing-stack/backup_write_key_until_the_bundle_is_uploaded"

// The vault keys of the key the bundle's uploads use: the database
// servers' write key on the production backup bucket.
const (
	backupWriteKeyIDVaultName          = "pgbackrest_b2_write_key_id"
	backupWriteApplicationKeyVaultName = "pgbackrest_b2_write_application_key"
)

// productionKeyFile is the production private key, which the key server role
// makes in the person's own home (roles/key_server/main.yml,
// create_the_persons_production_key) for the key server's SSH agent.
func (e *environment) productionKeyFile() string {
	return filepath.Join(e.home, ".ssh", "production_key")
}

// recoveryPassphraseWords is how many words the passphrase has. Eight words
// of the 2048 give 88 bits, and MMX's vault (age with scrypt) makes each
// guess cost a fixed amount of memory and time, so a copy of the bundle at
// the Git host or Backblaze cannot be opened by guessing.
const recoveryPassphraseWords = 8

func newRecoveryPassphrase() (string, error) {
	words := make([]string, recoveryPassphraseWords)
	for i := range words {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passphraseWordList))))
		if err != nil {
			return "", err
		}
		words[i] = passphraseWordList[n.Int64()]
	}
	return strings.Join(words, " "), nil
}

// recoveryPassphraseFile keeps the passphrase from the first account
// command until lock-the-key-server has saved the bundle, readable only by the
// person, so every command adds to the same bundle. MMX reads the bundle's
// passphrase from it.
func (e *environment) recoveryPassphraseFile(settings systemSettings) string {
	return filepath.Join(e.home, ".config", "monkeymaxxing-stack", settings.ProjectName+"_recovery_passphrase_until_the_bundle_is_saved")
}

// openTheBundle opens the recovery bundle with its passphrase, making the
// passphrase on first use. It returns no bundle when lock-the-key-server saved it
// already: the bundle exists and its passphrase file is gone. A later run,
// such as a key rotation, then leaves the bundle as it is.
func (e *environment) openTheBundle(settings systemSettings) (*savedKeys, string, error) {
	path := e.recoveryPassphraseFile(settings)
	var passphrase string
	text, err := os.ReadFile(path)
	switch {
	case err == nil:
		passphrase = strings.TrimSpace(string(text))
	case errors.Is(err, os.ErrNotExist):
		if e.repositoryHas(recoveryBundleFile) {
			return nil, "", nil
		}
		if passphrase, err = newRecoveryPassphrase(); err != nil {
			return nil, "", err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, "", err
		}
		if err := os.WriteFile(path, []byte(passphrase+"\n"), 0o600); err != nil {
			return nil, "", err
		}
		if err := e.giveToThePerson(path); err != nil {
			return nil, "", err
		}
	default:
		return nil, "", err
	}
	store := e.bundleVault(path)
	names := map[string]bool{}
	if e.repositoryHas(recoveryBundleFile) {
		if names, err = store.keys(); err != nil {
			return nil, "", err
		}
	}
	return &savedKeys{store: store, names: names}, passphrase, nil
}

// bundleVault is the bundle's MMX vault, which a test may replace. MMX runs
// from the passphrase's folder, which holds no project settings, so the
// bundle never depends on the project's MMX settings.
func (e *environment) bundleVault(passphraseFile string) vault {
	if e.bundleStore != nil {
		return e.bundleStore
	}
	return mmxVault{directory: filepath.Dir(passphraseFile), file: filepath.Join(e.directory, recoveryBundleFile), passwordFile: passphraseFile,
		asRoot: e.inTheCodingAgentsCheckout}
}

// beginAccountChange opens the vault for an account command and, during
// the setup, the recovery bundle, so each item the command saves goes into
// the bundle too.
func (e *environment) beginAccountChange(settings systemSettings) (*savedKeys, error) {
	saved, err := e.beginVaultChange()
	if err != nil {
		return nil, err
	}
	bundle, _, err := e.openTheBundle(settings)
	if err != nil {
		return nil, err
	}
	if bundle != nil {
		saved.copyInto, saved.copied = bundle, copiedIntoTheBundle
	}
	return saved, nil
}

// keepTheBackupWriteKey keeps the database backups' new write key, as root,
// for the bundle's upload at the lock.
func (e *environment) keepTheBackupWriteKey(keyID, applicationKey string) error {
	return e.writeFileAsRoot(e.backupWriteKeyFile, 0o600, []byte(keyID+"\n"+applicationKey+"\n"))
}

// readProviderCredential reads the server provider's credential from the
// key server's API proxy, where the key server's bootstrap put it. util01 uses the same
// credential, and the recovery bundle keeps it.
func (e *environment) readProviderCredential(settings systemSettings) (string, error) {
	path := proxyAPIs["server-provider"].file
	if _, signs := requestSigningMethods[settings.Vars.KeyServerProviderAPIAuthentication]; signs {
		path = signingCredentialFile
	}
	content, err := e.readRootFile(path)
	if err != nil {
		return "", fmt.Errorf("this key server has no server provider key in its API proxy yet (%v). Your coding agent puts it there when it sets up your key server; ask your coding agent", err)
	}
	if path == signingCredentialFile {
		var credential signingCredential
		if json.Unmarshal(content, &credential) != nil || credential.Token == "" {
			return "", fmt.Errorf("%s is not the API proxy's credential file", path)
		}
		return credential.Token, nil
	}
	// The proxy's one line: proxy_set_header HEADER "TOKEN";
	_, quoted, found := strings.Cut(strings.TrimSpace(string(content)), `"`)
	token, _, closed := strings.Cut(quoted, `"`)
	token = strings.TrimPrefix(token, "Bearer ")
	if !found || !closed || checkTokenValue("token", token) != nil {
		return "", fmt.Errorf("%s does not hold the API proxy's token line", path)
	}
	return token, nil
}

// bundleItemsFromTheAccounts lists the bundle items the account commands make,
// with the values lock-the-key-server reads from the key server, so lock-the-key-server can
// refuse before its first screen when an account command has not run.
func (e *environment) bundleItemsFromTheAccounts(settings systemSettings, bundle *savedKeys) (map[string]string, []string) {
	tokenFile := e.tokenFilePath(settings)
	values := map[string]string{bundleCloudflareKeyServerToken: tokenFileValue(tokenFile, keyServerTokenVariable)}
	if settings.hasStagingServer {
		values[bundleStagingAccessClientID] = tokenFileValue(tokenFile, stagingAccessClientIDVariable)
		values[bundleStagingAccessSecret] = tokenFileValue(tokenFile, stagingAccessClientSecretVariable)
	}
	var missing []string
	for key, value := range values {
		if value == "" {
			missing = append(missing, key)
		}
	}
	for key := range copiedIntoTheBundle {
		if !bundle.names[key] {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return values, missing
}

// rotatedBy names the rotation that makes a bundle item's value again when
// the vault holds it already: the command that made it skips a key the vault
// holds, so running it again would never fill the bundle.
var rotatedBy = map[string]string{
	"pgbackrest_repository_cipher_passphrase": "secrets --replace pgbackrest_repository_cipher_passphrase",
	"pgbackrest_b2_read_only_key_id":          "backblaze --replace-key pgbackrest_b2_read_only_key_id",
	"pgbackrest_b2_read_only_application_key": "backblaze --replace-key pgbackrest_b2_read_only_key_id",
}

// refuseMissingItems names each missing item and the command that makes it,
// or the rotation that makes it again when the vault holds it already.
// command is the command to run again then, such as lock-the-key-server.
func refuseMissingItems(missing []string, vault *savedKeys, command string) error {
	var named []string
	for _, key := range missing {
		madeWith := madeBy[key]
		if rotation := rotatedBy[key]; rotation != "" && vault != nil && vault.hasAll(key) {
			madeWith = rotation
		}
		if madeWith != "" {
			named = append(named, key+" (set-up-outside-services "+madeWith+")")
		} else {
			named = append(named, key)
		}
	}
	return fmt.Errorf("the recovery bundle lacks %s. Run the command named beside each, then run %s again", strings.Join(named, ", "), command)
}

// completeTheBundle adds the items the key server keeps in files and checks that
// the bundle holds every item.
func (e *environment) completeTheBundle(settings systemSettings, bundle *savedKeys, providerCredential string) error {
	if err := e.addTheKeyServersItems(settings, bundle, providerCredential, "lock-the-key-server"); err != nil {
		return err
	}
	return checkThePersonsItems(bundle, "lock-the-key-server")
}

// addTheKeyServersItems adds this key server's name, the items the key server keeps in
// files and the account commands' items, refusing with the missing ones'
// names. command is the command to run again then.
func (e *environment) addTheKeyServersItems(settings systemSettings, bundle *savedKeys, providerCredential, command string) error {
	if err := bundle.save(bundleKeyServerName, e.keyServerName); err != nil {
		return err
	}
	fromTheKeyServer := []struct{ key, path string }{
		{bundleVaultPassphrase, keyServerVaultPassphraseFile},
		{bundleProductionKey, e.productionKeyFile()},
		{bundleWireGuardKey, keyServerWireGuardPrivateKeyFile},
	}
	for _, item := range fromTheKeyServer {
		content, err := e.readRootFile(item.path)
		if err != nil {
			return fmt.Errorf("reading %s for the recovery bundle failed: %v", item.path, err)
		}
		if err := bundle.save(item.key, strings.TrimSpace(string(content))); err != nil {
			return err
		}
	}
	values, missing := e.bundleItemsFromTheAccounts(settings, bundle)
	if len(missing) > 0 {
		return refuseMissingItems(missing, nil, command)
	}
	values[bundleProviderCredential] = providerCredential
	for _, key := range sortedKeys(values) {
		if err := bundle.save(key, values[key]); err != nil {
			return err
		}
	}
	return nil
}

// checkThePersonsItems checks that the bundle holds the items only the
// person's screens make. command makes each.
func checkThePersonsItems(bundle *savedKeys, command string) error {
	var lacks []string
	for _, key := range []string{bundleConsolePassword, bundlePhoneCodeEmergencyCode} {
		if !bundle.names[key] {
			lacks = append(lacks, key)
		}
	}
	if len(lacks) > 0 {
		return fmt.Errorf("the recovery bundle lacks %s. Run %s again: it makes each", strings.Join(lacks, ", "), command)
	}
	return nil
}

func sortedKeys(values map[string]string) []string {
	var keys []string
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// uploadTheBundle copies the pushed bundle into the locked backup bucket
// with the kept write key; lock-the-key-server deletes the kept key's file once
// the upload is recorded.
func (e *environment) uploadTheBundle(settings systemSettings) error {
	kept, err := e.readRootFile(e.backupWriteKeyFile)
	if err != nil {
		return fmt.Errorf("the backup write key the backblaze command keeps for this upload is gone (%v). Run set-up-outside-services backblaze --replace-key %s, which makes a new one and keeps it, then run lock-the-key-server again", err, backupWriteKeyIDVaultName)
	}
	lines := trimmedLines(string(kept))
	if len(lines) != 2 {
		return fmt.Errorf("%s does not hold a key ID and a key", e.backupWriteKeyFile)
	}
	bucket, err := e.signInToTheBackupBucket(settings, lines[0], lines[1])
	if err != nil {
		return err
	}
	content, err := e.readRepositoryFile(recoveryBundleFile)
	if err != nil {
		return err
	}
	return bucket.upload(e.newBundleCopyName(), content)
}

// backupBucket is the production backup bucket, signed in with a write key,
// where each recovery bundle gets a copy. The bucket's lock keeps each copy
// from deletion; no lifecycle rule hides a current file, so each copy stays.
type backupBucket struct {
	e      *environment
	client *b2Client
	bucket *b2Bucket
}

// bundleDigestFileInfo is the file info that keeps a copy's SHA-256 at
// Backblaze, so a rerun can tell whether its own copy arrived.
const bundleDigestFileInfo = "bundle_sha256"

// signInToTheBackupBucket signs in to Backblaze with a write key on the
// production backup bucket and finds the bucket.
func (e *environment) signInToTheBackupBucket(settings systemSettings, keyID, applicationKey string) (*backupBucket, error) {
	client, err := authorizeB2(e.client(), e.b2AuthorizeURL, keyID, applicationKey)
	if err != nil {
		return nil, err
	}
	bucket, err := client.findBucket(settings.Vars.Backups.ProductionBucket)
	if err != nil {
		return nil, err
	}
	if bucket == nil {
		return nil, fmt.Errorf("Backblaze has no bucket %s for the recovery bundle's copy", settings.Vars.Backups.ProductionBucket)
	}
	return &backupBucket{e: e, client: client, bucket: bucket}, nil
}

// newBundleCopyName names a new copy of the bundle by the time it is made.
func (e *environment) newBundleCopyName() string {
	return "recovery_bundle/recovery_bundle_" + e.now().UTC().Format("20060102T150405Z") + ".age"
}

// upload copies a bundle into the bucket as name, with its SHA-256.
func (b *backupBucket) upload(name string, content []byte) error {
	info := map[string]string{bundleDigestFileInfo: sha256Hex(content)}
	if _, err := b.client.uploadFile(b.bucket.BucketID, name, "application/octet-stream", content, info); err != nil {
		return err
	}
	b.e.say("Copied the recovery bundle into the locked backup bucket %s as %s.", b.bucket.BucketName, name)
	return nil
}

// holds says whether the bucket holds a copy named name whose SHA-256 is
// digest.
func (b *backupBucket) holds(name, digest string) (bool, error) {
	info, err := b.client.fileInfoOf(b.bucket.BucketID, name)
	if err != nil {
		return false, err
	}
	return info != nil && info[bundleDigestFileInfo] == digest, nil
}

// trimmedLines splits a file's text into its non-empty lines.
func trimmedLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
