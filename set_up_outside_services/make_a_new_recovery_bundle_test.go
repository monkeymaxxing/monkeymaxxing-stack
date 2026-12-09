package main

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// remakeHarness is a key server whose lock is done, whose recovery passphrase is
// lost: lock-the-key-server ran, the lock stage locked the key server, and the phone
// code is set up. consolePassword is the one the lock showed, which the
// person types from the password manager; phoneCodes records each set of
// emergency codes the phone code was given.
type remakeHarness struct {
	*lockHarness
	oldPassphrase, oldHash, oldBundle, oldVault string
	consolePassword                             string
	phoneCodes                                  []string
}

func newRemakeHarness(t *testing.T) *remakeHarness {
	t.Helper()
	h := &remakeHarness{lockHarness: newLockHarness(t)}
	h.accounts()
	if err := runLockTheKeyServer(h.e); err != nil {
		t.Fatalf("lock-the-key-server: %v\n%s", err, h.out)
	}
	h.e.keyServerIsLocked = func() bool { return true }
	h.rootFiles[keyServerPhoneCodeFile] = "JBSWY3DPEHPK3PXP\n\" TOTP_AUTH\n" + emergencyCodes + "\n"
	h.e.replaceEmergencyCodes = h.swapTheCodes
	h.oldPassphrase, h.oldHash = h.passphrase, h.vault.values[consolePasswordVaultKey]
	h.oldBundle = h.repositoryBundle()
	h.oldVault = h.repositoryFile(vaultFile)
	shown := regexp.MustCompile(`----\n  ([a-z-]+)\n  ----`).FindAllStringSubmatch(h.out.String(), -1)
	h.consolePassword = shown[len(shown)-1][1]
	lockPrompt := h.e.prompt
	h.e.prompt = func(label string) (string, error) {
		if strings.Contains(label, "Console password") {
			return h.consolePassword, nil
		}
		return lockPrompt(label)
	}
	h.out.Reset()
	return h
}

// swapTheCodes gives the phone code new emergency codes as
// set-up-the-phone-code does: the secret and options stay, the codes change.
func (h *remakeHarness) swapTheCodes(codes string) error {
	h.phoneCodes = append(h.phoneCodes, codes)
	h.rootFiles[keyServerPhoneCodeFile] = "JBSWY3DPEHPK3PXP\n\" TOTP_AUTH\n" + codes + "\n"
	return nil
}

func (h *remakeHarness) repositoryBundle() string {
	h.t.Helper()
	return h.repositoryFile(recoveryBundleFile)
}

func (h *remakeHarness) repositoryFile(name string) string {
	h.t.Helper()
	content, err := os.ReadFile(filepath.Join(h.e.directory, name))
	if err != nil {
		h.t.Fatal(err)
	}
	return string(content)
}

// requireTheVaultUnchanged says the vault's file and its console password
// hash are as the lock left them: the command never changes the vault.
func (h *remakeHarness) requireTheVaultUnchanged() {
	h.t.Helper()
	if h.vault.values[consolePasswordVaultKey] != h.oldHash || h.repositoryFile(vaultFile) != h.oldVault {
		h.t.Error("the vault changed")
	}
}

// bundleValue reads one item of the repository's bundle with the passphrase
// the screen showed last.
func (h *remakeHarness) bundleValue(key string) string {
	h.t.Helper()
	passwordFile := filepath.Join(h.t.TempDir(), "passphrase")
	writeFile(h.t, passwordFile, h.passphrase+"\n")
	if err := os.Chmod(passwordFile, 0o600); err != nil {
		h.t.Fatal(err)
	}
	value, err := mmxVault{directory: h.t.TempDir(), file: filepath.Join(h.e.directory, recoveryBundleFile), passwordFile: passwordFile}.value(key)
	if err != nil {
		h.t.Fatalf("the new passphrase does not open the new bundle's %s: %v", key, err)
	}
	return value
}

func (h *remakeHarness) lockedCopies() int {
	h.b2.Lock()
	defer h.b2.Unlock()
	copies := 0
	for _, file := range h.b2.Files {
		if strings.HasPrefix(file.Name, "recovery_bundle/") && file.Mode == "compliance" {
			copies++
		}
	}
	return copies
}

// requireNothingChanged says a stopped run left the vault, the phone code,
// the repository's bundle and the checkout as they were, and no folder with
// a passphrase on the key server.
func (h *remakeHarness) requireNothingChanged() {
	h.t.Helper()
	h.requireTheVaultUnchanged()
	if len(h.phoneCodes) > 0 {
		h.t.Error("the phone code got new emergency codes")
	}
	if h.repositoryBundle() != h.oldBundle {
		h.t.Error("the repository's recovery bundle changed")
	}
	if status := h.git(h.e.directory, "status", "--porcelain"); status != "" {
		h.t.Errorf("the checkout has changes: %s", status)
	}
	if _, err := os.Stat(h.e.newBundleDirectory(mustSettings(h.t, h.e))); !os.IsNotExist(err) {
		h.t.Error("the new bundle's folder, with its passphrase, stays on the key server")
	}
}

// After a finished lock whose recovery passphrase is lost, the new bundle
// opens with the new passphrase alone and holds every item the lock
// requires, with the key server's current values, the console password the person
// typed and new emergency codes. It is pushed in place of the old bundle and
// copied into the locked backup bucket, the vault is unchanged, and no
// secret shows on the screen.
func TestANewRecoveryBundleOpensWithTheNewPassphraseAndHoldsEveryItem(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	if err := runMakeANewRecoveryBundle(h.e); err != nil {
		t.Fatalf("make-a-new-recovery-bundle: %v\n%s", err, h.out)
	}
	output := h.out.String()
	if h.passphrase == h.oldPassphrase || strings.Count(output, h.passphrase) != 1 {
		t.Fatal("the new passphrase is the old one, or shows more than once")
	}
	if !strings.Contains(output, "Committed the new recovery bundle as commit") || strings.Contains(output, "servers' next run") {
		t.Errorf("the run does not say it published the bundle alone:\n%s", output)
	}
	if !strings.Contains(output, "Save it in place of the old one in 1Password") {
		t.Errorf("the passphrase screen does not say to replace the old one:\n%s", output)
	}

	// The new passphrase opens the bundle in the repository, and each item
	// holds the key server's value.
	keys := h.bundleKeys()
	if len(keys) != 11 {
		t.Errorf("the new bundle holds %d items, want the lock's 11: %v", len(keys), keys)
	}
	want := map[string]string{
		bundleVaultPassphrase:          vaultPassphrase,
		bundleProductionKey:            "-----BEGIN OPENSSH PRIVATE KEY-----\nproduction\n-----END OPENSSH PRIVATE KEY-----",
		bundleWireGuardKey:             "wireguardprivatekeyvalue=",
		bundleProviderCredential:       providerToken,
		bundleCloudflareKeyServerToken: tokenFileValue(h.e.tokenFilePath(mustSettings(t, h.e)), keyServerTokenVariable),
	}
	for key := range copiedIntoTheBundle {
		want[key] = h.vault.values[key]
	}
	for key, value := range want {
		if got := h.bundleValue(key); got != value || value == "" {
			t.Errorf("the new bundle's %s is not the key server's value", key)
		}
	}
	// The phone code got the new emergency codes the bundle holds, five
	// codes of 8 digits, none of the old ones.
	codes := h.bundleValue(bundlePhoneCodeEmergencyCode)
	if len(h.phoneCodes) != 1 || h.phoneCodes[0] != codes || !regexp.MustCompile(`^([1-9][0-9]{7}\n){4}[1-9][0-9]{7}$`).MatchString(codes) {
		t.Errorf("the phone code got %q, the bundle holds %q", h.phoneCodes, codes)
	}
	for _, old := range strings.Fields(emergencyCodes) {
		if strings.Contains(codes, old) {
			t.Errorf("the new emergency codes keep the old %s", old)
		}
	}
	if got := h.bundleValue(bundleConsolePassword); got != h.consolePassword {
		t.Errorf("the new bundle's console password is %q, want the typed current one", got)
	}
	if strings.Contains(output, "----\n  ") {
		t.Errorf("the run showed a new console password:\n%s", output)
	}
	h.requireTheVaultUnchanged()

	// Pushed alone, and a second locked copy at Backblaze.
	if files := strings.TrimSpace(h.git(h.e.directory, "--git-dir", h.origin, "diff-tree", "--no-commit-id", "--name-only", "-r", "main")); files != recoveryBundleFile {
		t.Errorf("the push changes %q, want the bundle alone", files)
	}
	if copies := h.lockedCopies(); copies != 2 {
		t.Errorf("want the lock's copy and the new one at Backblaze, got %d", copies)
	}
	if _, err := os.Stat(h.e.newBundleDirectory(mustSettings(t, h.e))); !os.IsNotExist(err) {
		t.Error("the new bundle's folder, with its passphrase, stays on the key server")
	}
	h.requireNoSecretInOutput(providerToken, masterKey, vaultPassphrase, h.consolePassword, strings.Fields(codes)[0])
}

// The bundle covers the key server that made it: a teammate's key02 that makes
// a new bundle names itself on the passphrase screen, in the bundle, in the
// results file and in the commit, so a rebuild gives back key02.
func TestANewRecoveryBundleNamesTheKeyServerItCovers(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	if got := h.bundleValue(bundleKeyServerName); got != "key01" {
		t.Errorf("the lock's bundle names %q, want key01", got)
	}
	if got := h.results().ForTheCodingAgent[recoveryBundleKeyServerNote]; got != "key01" {
		t.Errorf("the lock's results name %q, want key01", got)
	}
	h.e.keyServerName = "key02"
	if err := runMakeANewRecoveryBundle(h.e); err != nil {
		t.Fatalf("make-a-new-recovery-bundle: %v\n%s", err, h.out)
	}
	if !strings.Contains(h.out.String(), "This recovery bundle rebuilds key02, this key server.") {
		t.Errorf("the passphrase screen does not name key02:\n%s", h.out)
	}
	if got := h.bundleValue(bundleKeyServerName); got != "key02" {
		t.Errorf("the new bundle names %q, want key02", got)
	}
	if got := h.results().ForTheCodingAgent[recoveryBundleKeyServerNote]; got != "key02" {
		t.Errorf("the results name %q, want key02", got)
	}
	if message := h.git(h.e.directory, "--git-dir", h.origin, "log", "-1", "--format=%B", "main"); !strings.Contains(message, "The recovery bundle covers key02.") {
		t.Errorf("the commit does not name key02:\n%s", message)
	}
}

// A console password that does not match the vault's hash is asked once
// more; a second wrong one stops the run before the passphrase screen, with
// the rotation named, and changes nothing.
func TestAWrongConsolePasswordTwiceChangesNothing(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	asked := 0
	lockPrompt := h.e.prompt
	h.e.prompt = func(label string) (string, error) {
		if strings.Contains(label, "Console password") {
			asked++
			return "bcdef-bcdef-bcdef-bcdef", nil
		}
		return lockPrompt(label)
	}
	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), "rotate_a_secret.md") || !strings.Contains(err.Error(), "nothing changed") {
		t.Fatalf("want a stop that names the rotation and says nothing changed, got %v", err)
	}
	if asked != 2 || strings.Contains(h.out.String(), "step 2 of 2") {
		t.Fatalf("want two tries and no passphrase screen, got %d tries:\n%s", asked, h.out)
	}
	h.requireNothingChanged()
	if h.lockedCopies() != 1 {
		t.Error("a copy was uploaded")
	}
}

// The gate is the key server's lock itself, not lock-the-key-server's record: a key server
// whose lock-the-key-server finished but whose lock stage has not run is refused,
// with lock-the-key-server named, before any screen.
func TestANewRecoveryBundleWaitsForTheLock(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	h.e.keyServerIsLocked = func() bool { return false }
	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), "lock-the-key-server") {
		t.Fatalf("want a refusal naming lock-the-key-server, got %v", err)
	}
	if strings.Contains(h.out.String(), "step 1 of 2") {
		t.Fatal("the refusal came after a screen")
	}
	h.requireNothingChanged()
}

// A rebuilt key server, or a teammate's, is locked by the lock stage alone and
// never ran lock-the-key-server: it makes a new bundle too.
func TestANewRecoveryBundleOnARebuiltKeyServer(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	if err := h.e.updateResults(func(r *setupResults) { *r = setupResults{} }); err != nil {
		t.Fatal(err)
	}
	if err := runMakeANewRecoveryBundle(h.e); err != nil {
		t.Fatalf("make-a-new-recovery-bundle on a rebuilt key server: %v\n%s", err, h.out)
	}
	if h.repositoryBundle() == h.oldBundle || h.lockedCopies() != 2 {
		t.Error("no new bundle was saved and copied")
	}
}

// A missing input stops the run before its first screen, and changes
// nothing.
func TestANewRecoveryBundleChecksEveryInputBeforeAScreen(t *testing.T) {
	t.Parallel()
	for _, stop := range []struct {
		name, want string
		cause      func(h *remakeHarness)
	}{
		{"no phone code", keyServerPhoneCodeFile, func(h *remakeHarness) { h.rootFiles[keyServerPhoneCodeFile] = "" }},
		{"no WireGuard key", keyServerWireGuardPrivateKeyFile, func(h *remakeHarness) { delete(h.rootFiles, keyServerWireGuardPrivateKeyFile) }},
		{"Backblaze refuses the write key", "Backblaze", func(h *remakeHarness) { h.b2.Failures["b2_authorize_account"] = "malformed" }},
	} {
		t.Run(stop.name, func(t *testing.T) {
			h := newRemakeHarness(t)
			stop.cause(h)
			err := runMakeANewRecoveryBundle(h.e)
			if err == nil || !strings.Contains(err.Error(), stop.want) {
				t.Fatalf("want a refusal naming %s, got %v", stop.want, err)
			}
			if strings.Contains(h.out.String(), "step 1 of 2") {
				t.Fatalf("the refusal came after a screen:\n%s", h.out)
			}
			h.requireNothingChanged()
		})
	}
}

// The record of a staged bundle: the folder stays, with the copy's name and
// the bundle's SHA-256, while the phone code, the vault and the
// repository's bundle are as they were.
func (h *remakeHarness) requireAStagedBundleOnly() {
	h.t.Helper()
	h.requireTheVaultUnchanged()
	if len(h.phoneCodes) > 0 || h.repositoryBundle() != h.oldBundle {
		h.t.Error("the phone code or the repository's bundle changed before the upload")
	}
	if _, err := os.Stat(filepath.Join(h.e.newBundleDirectory(mustSettings(h.t, h.e)), copyRecordFile)); err != nil {
		h.t.Errorf("the staged bundle's record is gone: %v", err)
	}
}

// requireTheRerunFinishes reruns the command and checks that it showed no
// screen, kept the passphrase, gave the phone code the bundle's codes once,
// pushed the bundle alone, left copies copies at Backblaze, and removed the
// folder.
func (h *remakeHarness) requireTheRerunFinishes(copies int) {
	h.t.Helper()
	passphrase := h.passphrase
	h.out.Reset()
	if err := runMakeANewRecoveryBundle(h.e); err != nil {
		h.t.Fatalf("the rerun: %v\n%s", err, h.out)
	}
	if strings.Contains(h.out.String(), "step 1 of 2") || strings.Contains(h.out.String(), "step 2 of 2") || h.passphrase != passphrase {
		h.t.Fatalf("the rerun showed a screen again:\n%s", h.out)
	}
	if got := h.lockedCopies(); got != copies {
		h.t.Errorf("want %d locked copies at Backblaze, got %d", copies, got)
	}
	h.requireTheVaultUnchanged()
	if len(h.phoneCodes) != 1 || h.phoneCodes[0] != h.bundleValue(bundlePhoneCodeEmergencyCode) {
		h.t.Errorf("the phone code got %d sets of codes, want the bundle's once", len(h.phoneCodes))
	}
	if files := strings.TrimSpace(h.git(h.e.directory, "--git-dir", h.origin, "diff-tree", "--no-commit-id", "--name-only", "-r", "main")); files != recoveryBundleFile {
		h.t.Errorf("the push changes %q, want the bundle alone", files)
	}
	if h.bundleValue(bundleConsolePassword) != h.consolePassword {
		h.t.Error("the published bundle does not open with the passphrase the person saved")
	}
	if _, err := os.Stat(h.e.newBundleDirectory(mustSettings(h.t, h.e))); !os.IsNotExist(err) {
		h.t.Error("the new bundle's folder, with its passphrase, stays on the key server")
	}
}

// Backblaze refuses the upload after the person saved the passphrase: the
// run changes nothing live and keeps the bundle, and the rerun copies that
// same bundle, with no new passphrase.
func TestARefusedUploadKeepsTheBundleForTheRerun(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	h.b2.Failures["b2_upload_file"] = "malformed"
	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(h.out.String(), "step 2 of 2") || !strings.Contains(err.Error(), "it copies this bundle into the backup bucket and makes no new passphrase") {
		t.Fatalf("want a stop at the upload after both screens that says the rerun copies this bundle, got %v\n%s", err, h.out)
	}
	if h.lockedCopies() != 1 {
		t.Error("a copy was uploaded")
	}
	h.requireAStagedBundleOnly()
	h.requireTheRerunFinishes(2)
}

// Backblaze keeps the upload but its answer never arrives: the rerun finds
// that copy by its name and SHA-256 and makes no second one.
func TestAnUploadWhoseAnswerIsLostIsNotMadeTwice(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	h.b2.Failures["b2_upload_file"] = "drop"
	if err := runMakeANewRecoveryBundle(h.e); err == nil {
		t.Fatal("want a stop when the upload's answer is lost")
	}
	if h.lockedCopies() != 2 {
		t.Fatal("the stand-in did not keep the upload")
	}
	h.requireAStagedBundleOnly()
	h.requireTheRerunFinishes(2)
	if !strings.Contains(h.out.String(), "holds this bundle already") {
		t.Errorf("the rerun did not say the bucket holds the copy:\n%s", h.out)
	}
}

// A run that stops after the upload keeps what it needs, and the rerun
// finishes that bundle: no new screen, no second upload, and the phone's
// codes are the uploaded bundle's.
func TestAStopAfterTheUploadFinishesOnTheRerun(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	failedOnce := false
	h.e.replaceEmergencyCodes = func(codes string) error {
		if !failedOnce {
			failedOnce = true
			return errors.New("set-up-the-phone-code --replace-emergency-codes stopped (exit status 1)")
		}
		return h.swapTheCodes(codes)
	}
	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), "run "+makeANewRecoveryBundleCommand+" again: it finishes publishing this bundle") {
		t.Fatalf("want a stop after the upload that says the rerun finishes it, got %v", err)
	}
	if h.lockedCopies() != 2 || h.repositoryBundle() != h.oldBundle || len(h.phoneCodes) != 0 {
		t.Fatal("the stop is not right after the upload")
	}
	h.requireTheRerunFinishes(2)
}

// The push fails after the phone code got the new codes: the stop gives one
// instruction, to run the command again, and the rerun pushes the commit
// without giving the phone code the codes again, so a code the person used
// meanwhile stays used.
func TestAFailedPushFinishesOnTheRerunWithoutGivingTheCodesAgain(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	origin := h.origin
	h.e.replaceEmergencyCodes = func(codes string) error {
		h.git(h.e.directory, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "unreachable"))
		return h.swapTheCodes(codes)
	}
	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), "run "+makeANewRecoveryBundleCommand+" again: it finishes publishing this bundle") || strings.Contains(err.Error(), "do not run") {
		t.Fatalf("want one instruction, to run the command again, got %v", err)
	}
	if len(h.phoneCodes) != 1 {
		t.Fatal("the stop is not after the phone code got the codes")
	}
	h.git(h.e.directory, "remote", "set-url", "origin", origin)
	h.requireTheRerunFinishes(2)
}

// The phone code got the new codes but the run stopped before it noted
// that, and the person used one of the new codes meanwhile: the rerun reads
// the phone code itself, sees only the bundle's codes there, and does not
// give them again, so the used code stays used.
func TestAStopRightAfterTheSwapNeverRevivesAUsedCode(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	h.e.replaceEmergencyCodes = func(codes string) error {
		h.e.replaceEmergencyCodes = h.swapTheCodes
		if err := h.swapTheCodes(codes); err != nil {
			return err
		}
		return errors.New("the key server lost power")
	}
	if err := runMakeANewRecoveryBundle(h.e); err == nil {
		t.Fatal("want a stop right after the swap")
	}
	used := strings.SplitN(h.phoneCodes[0], "\n", 2)[0]
	h.rootFiles[keyServerPhoneCodeFile] = strings.Replace(h.rootFiles[keyServerPhoneCodeFile], used+"\n", "", 1)
	h.requireTheRerunFinishes(2)
	if strings.Contains(h.rootFiles[keyServerPhoneCodeFile], used) {
		t.Error("the rerun revived a used emergency code")
	}
}

// A teammate pushes to main while the person is at the screens: the
// publish lands on top of the teammate's commit.
func TestATeammatesPushDuringTheScreensIsKept(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	remakePrompt := h.e.prompt
	pushed := false
	h.e.prompt = func(label string) (string, error) {
		if strings.Contains(label, "Console password") && !pushed {
			pushed = true
			teammate := t.TempDir()
			h.git(teammate, "clone", "--quiet", h.origin, ".")
			writeFile(t, filepath.Join(teammate, "teammate.txt"), "a teammate's change\n")
			h.git(teammate, "add", "teammate.txt")
			h.git(teammate, "commit", "--quiet", "-m", "A teammate's change")
			h.git(teammate, "push", "--quiet", "origin", "HEAD:main")
		}
		return remakePrompt(label)
	}
	if err := runMakeANewRecoveryBundle(h.e); err != nil {
		t.Fatalf("make-a-new-recovery-bundle: %v\n%s", err, h.out)
	}
	if log := h.git(h.e.directory, "--git-dir", h.origin, "log", "--format=%s", "-2", "main"); !strings.Contains(log, "A teammate's change") || !strings.Contains(log, "Replace the recovery bundle") {
		t.Errorf("main lacks the teammate's commit or the bundle's:\n%s", log)
	}
}

// Two runs at once would share one folder, so the second is refused before
// it changes anything.
func TestANewRecoveryBundleOneRunAtATime(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	release, err := h.e.oneRunAtATime()
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	err = runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), "another terminal") {
		t.Fatalf("want a refusal of the second run, got %v", err)
	}
	if strings.Contains(h.out.String(), "step 1 of 2") {
		t.Fatal("the refusal came after a screen")
	}
}

// The settings and the inventory are read after the pull: a staging01 a
// teammate pushed is in the bundle's check, so this key server, without staging's
// Access token, is refused.
func TestANewRecoveryBundleReadsTheSettingsAfterThePull(t *testing.T) {
	t.Parallel()
	h := newRemakeHarness(t)
	teammate := t.TempDir()
	h.git(teammate, "clone", "--quiet", h.origin, ".")
	writeFile(t, filepath.Join(teammate, inventoryFile), "groups:\n  staging_server:\n    nodes: [staging01]\n")
	h.git(teammate, "commit", "--quiet", "-am", "Add staging01")
	h.git(teammate, "push", "--quiet", "origin", "HEAD:main")

	err := runMakeANewRecoveryBundle(h.e)
	if err == nil || !strings.Contains(err.Error(), bundleStagingAccessClientID) {
		t.Fatalf("want a refusal naming %s, got %v", bundleStagingAccessClientID, err)
	}
	if strings.Contains(h.out.String(), "step 1 of 2") {
		t.Fatal("the refusal came after a screen")
	}
}

// Ctrl-C at a screen removes the folder that holds the new passphrase. The
// stop exits the process, so a child test process runs the command, and
// this test presses Ctrl-C.
func TestCtrlCRemovesTheNewPassphrase(t *testing.T) {
	if os.Getenv("REMAKE_WAITS_AT_A_SCREEN") == "" {
		t.Skip("runs only as TestCtrlCRemovesTheNewPassphraseFromAScreen's child")
	}
	h := newRemakeHarness(t)
	h.e.handleInterrupts()
	remakePrompt := h.e.prompt
	h.e.prompt = func(label string) (string, error) {
		if strings.Contains(label, "Recovery passphrase") {
			os.Stdout.WriteString("waiting " + h.e.newBundleDirectory(mustSettings(t, h.e)) + "\n")
			select {}
		}
		return remakePrompt(label)
	}
	_ = runMakeANewRecoveryBundle(h.e)
	t.Fatal("the command did not wait at the screen")
}

func TestCtrlCRemovesTheNewPassphraseFromAScreen(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("mmx"); err != nil {
		t.Skip("needs mmx on PATH")
	}
	child := exec.Command(os.Args[0], "-test.run=^TestCtrlCRemovesTheNewPassphrase$", "-test.count=1")
	// The child's own temporary folders stay after its stop; this test's
	// cleanup removes them.
	child.Env = append(os.Environ(), "REMAKE_WAITS_AT_A_SCREEN=1", "TMPDIR="+t.TempDir())
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	folder := ""
	lines := bufio.NewScanner(output)
	for lines.Scan() {
		if after, found := strings.CutPrefix(lines.Text(), "waiting "); found {
			folder = after
			break
		}
	}
	if folder == "" {
		_ = child.Process.Kill()
		t.Fatal("the child never reached the screen")
	}
	if _, err := os.Stat(filepath.Join(folder, "recovery_passphrase")); err != nil {
		_ = child.Process.Kill()
		t.Fatalf("the folder holds no passphrase at the screen: %v", err)
	}
	if err := child.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	select {
	case err = <-done:
	case <-time.After(30 * time.Second):
		_ = child.Process.Kill()
		t.Fatal("Ctrl-C did not stop the command")
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 130 {
		t.Errorf("want exit 130 after Ctrl-C, got %v", err)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Error("the folder with the new passphrase stays after Ctrl-C")
	}
}

func mustSettings(t *testing.T, e *environment) systemSettings {
	t.Helper()
	settings, err := readSystemSettings(e.readRepositoryFile)
	if err != nil {
		t.Fatal(err)
	}
	return settings
}
