// set-up-outside-services does the account and secret work of the
// Monkeymaxxing Stack's setup on a key server: the buckets and keys at
// Backblaze, the tokens and R2 keys at Cloudflare, the vault's other
// secrets, the person's own tokens on the key server, and the recovery bundle. The
// person runs it on the key server from the laptop, with a short SSH entry such as
// ssh key01-secrets. It asks for each master credential at a hidden
// prompt, keeps it in memory only, and saves each new key straight into the
// vault of the key server's checkout of the systems repository with `mmx secrets
// set`. docs/design.md, "Account and secret setup from the key server",
// records the design.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

// version is set at release build time: -ldflags "-X main.version=..."
var version = "development"

const usage = `set-up-outside-services sets up accounts, vault secrets, and recovery on the key server.

Usage:
  set-up-outside-services <command> [options]

Account setup:
  backblaze                   Create B2 backup buckets, verify locks, and save server keys
  cloudflare                  Set up Cloudflare domain, tunnels, R2 buckets, status page, and tokens
  secrets                     Save missing vault secrets (hidden prompts and random values)
  save-a-key KEY              Save one registry or outside-service key after checking it

Key server and recovery:
  lock-the-key-server         Set console password, recovery passphrase, and phone code (ssh key01-lock)
  make-a-new-recovery-bundle  Rebuild recovery_bundle.age with a new passphrase and emergency codes
  personal-token              Replace your server-provider token or save staging Access credentials

Automation and info:
  from-the-coding-agent       Run an account command via sudo with keys on stdin (prints no secrets)
  version                     Print this program's version

Run from your laptop via ssh -t key01 (or ssh key01-lock). Commands work in
/home/coding-agent/systems_repository and commit/push vault changes to util01.
Status notes (never secrets) go to /var/lib/monkeymaxxing-stack/setup_results.json.

Run "set-up-outside-services <command> --help" for per-command flags and details.
`

var commandHelp = map[string]string{
	"backblaze": `Usage:
  set-up-outside-services backblaze [--replace-key VAULT_KEY]... [--delete-the-old-keys-at-once]

Create every B2 bucket with its lock and lifecycle rule, verify each lock with a
test file, and save each server's limited key in the vault using the account's
master application key (kept in memory only).

Options:
  --replace-key VAULT_KEY        Rotate one saved key (for example, pgbackrest_b2_write_key_id).
                                 The old key keeps working until every_server runs and you press Enter.
  --delete-the-old-keys-at-once  Delete replaced old keys immediately without waiting (after a break-in).
`,
	"cloudflare": `Usage:
  set-up-outside-services cloudflare [--account-id ID] [--replace-key NAME]... [--replace-every-key] [--delete-the-old-keys-at-once]
  set-up-outside-services cloudflare --delete-tokens-of-person NAME

From one link token you create with the printed link: find the account, add your
domain and scan its DNS records, configure workers.dev, make your key server's
Cloudflare token (in the API proxy and your token file), tunnels, R2 buckets and
keys, the MMHotline-down alarm token, the status page and your posting key, and
Access login methods (Passkeys and One-time PIN, plus staging's service token).
The link token is deleted when the command ends.

Options:
  --account-id ID                 Name the Cloudflare account when the link token reaches several.
  --replace-key NAME              Rotate one saved key (for example, shop_R2_ACCESS_KEY_ID).
  --replace-every-key             Rotate every Cloudflare key this system uses.
  --delete-the-old-keys-at-once   Delete replaced old keys immediately without waiting (after a break-in).
  --delete-tokens-of-person NAME  Delete Cloudflare tokens made for a leaving teammate (their key server username).
`,
	"secrets": `Usage:
  set-up-outside-services secrets [--replace KEY]

Save every vault secret the servers read that the vault lacks: website keys at
hidden prompts (with links to where each is created), and random values nobody
needs to see. Commits and pushes the vault when finished.

Options:
  --replace KEY  Re-enter or regenerate one key only. Using
                 --replace shared_root_console_password_hash creates a new
                 shared root console password, shown once for your password manager.
`,
	"save-a-key": `Usage:
  set-up-outside-services save-a-key KEY

Save one key only you can give, at a hidden prompt, after checking it against its
service: container_registry_read_only_token or an app's outside-service key (such
as shop_STRIPE_API_KEY). Asks for nothing else.
`,
	"lock-the-key-server": `Usage:
  set-up-outside-services lock-the-key-server

Run in your own terminal (ssh key01-lock) as the setup's last step: set the
servers' shared root console password (shown once), your recovery passphrase
(shown once), and your phone code. Verifies recovery_bundle.age, commits and
pushes it with the vault, and uploads a copy to the locked backup bucket.
A rerun continues where an earlier run stopped.
`,
	"make-a-new-recovery-bundle": `Usage:
  set-up-outside-services make-a-new-recovery-bundle

Run in your own terminal on a locked key server after a lost recovery passphrase:
creates a new recovery_bundle.age with a new recovery passphrase (shown once),
your servers' current console password (typed from your password manager), and new
phone-code emergency codes (saved only in the bundle). Uploads the bundle to the
locked backup bucket, then commits and pushes it. Your phone needs no new scan.
`,
	"personal-token": `Usage:
  set-up-outside-services personal-token server-provider --server-listing-path PATH [--token-header NAME]
  set-up-outside-services personal-token staging-access

Commands:
  server-provider  Replace your server provider token in the key server's API proxy
                   after checking it. PATH is the provider guide's server listing
                   (such as servers for Hetzner Cloud). NAME is the header for a
                   provider without Authorization: Bearer (such as X-Auth-Token for
                   Scaleway). Signed providers (OVHcloud, AWS, Google Cloud) prompt
                   for each credential value or key file.
  staging-access   Save staging's Access service token from your password manager
                   into your token file on a key server where cloudflare did not make it.
`,
	"from-the-coding-agent": `Usage:
  set-up-outside-services from-the-coding-agent backblaze
  set-up-outside-services from-the-coding-agent cloudflare [--account-id ID]
  set-up-outside-services from-the-coding-agent save-a-key KEY
  set-up-outside-services from-the-coding-agent random-secrets

Runs an account command as root through the key server's sudo rule with each key
read from standard input (one value per line), so no key appears in agent chat:
  backblaze       Reads master keyID and applicationKey on stdin.
  cloudflare      Reads the link token on stdin.
  save-a-key KEY  Reads the value for container_registry_read_only_token or an app key on stdin.
  random-secrets  Generates all missing random vault secrets (reads nothing).
`,
	"version": `Usage:
  set-up-outside-services version

Print this program's version.
`,
}

func helpText(arguments []string) (string, bool, error) {
	if len(arguments) == 0 || arguments[0] == "--help" || arguments[0] == "-h" {
		return usage, true, nil
	}
	if arguments[0] == "help" {
		if len(arguments) == 1 {
			return usage, true, nil
		}
		if len(arguments) > 2 {
			return "", true, fmt.Errorf("help takes at most one command name: %w", errUsage)
		}
		text, ok := commandHelp[arguments[1]]
		if !ok {
			return "", true, fmt.Errorf("unknown command %q: %w", arguments[1], errUsage)
		}
		return text, true, nil
	}
	if text, ok := commandHelp[arguments[0]]; ok {
		for _, arg := range arguments[1:] {
			if arg == "--help" || arg == "-h" {
				return text, true, nil
			}
		}
	}
	return "", false, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(arguments []string, out, errorOut io.Writer) int {
	if text, handled, err := helpText(arguments); handled {
		if err != nil {
			fmt.Fprintf(errorOut, "Stopped: %v.\n", trimPeriod(err.Error()))
			return 4
		}
		fmt.Fprint(out, text)
		return 0
	}
	if arguments[0] == "version" {
		fmt.Fprintf(out, "set-up-outside-services %s\n", version)
		return 0
	}
	var err error
	switch arguments[0] {
	case writeProxyFileCommand:
		err = runWriteAPITokenProxyFile(arguments[1:], os.Stdin, out)
	case apiProxyCommand:
		err = runProviderAPIProxy(arguments[1:])
	case fromTheCodingAgentCommand:
		return codingAgentExitCode(runFromTheCodingAgent(arguments[1:], os.Stdin, out), errorOut)
	default:
		var e *environment
		e, err = newEnvironment(out)
		if err == nil {
			err = e.dispatch(arguments)
		}
	}
	if err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintf(errorOut, "Stopped: %v.\n", trimPeriod(err.Error()))
			return 4
		}
		// The plain sentence comes first, the technical line after it.
		fmt.Fprintf(errorOut, "%s\n\nTechnical line for your coding agent:\n", failureInPlainWords(arguments[0]))
		fmt.Fprintf(errorOut, "Stopped: %v.\n", trimPeriod(err.Error()))
		return 1
	}
	return 0
}

// codingAgentExitCode prints a stop of from-the-coding-agent for the coding
// agent alone: the reason, which never holds a secret, on standard error.
func codingAgentExitCode(err error, errorOut io.Writer) int {
	if err == nil {
		return 0
	}
	fmt.Fprintf(errorOut, "Stopped: %v.\n", trimPeriod(err.Error()))
	if errors.Is(err, errUsage) {
		return 4
	}
	return 1
}

// failureInPlainWords says, before any technical line: what failed, whether
// anything is harmed, and what happens next. The reason it claims no
// undo or rollback: the commands undo nothing they finished, and none of
// them touches the person's site or servers when it stops.
func failureInPlainWords(command string) string {
	what := "The command " + command + " stopped before it finished."
	if command == "lock-the-key-server" {
		what = "Locking your key server stopped before it finished."
	}
	return what + "  Nothing that it already finished is undone, and your site and servers are not affected.  " +
		"Tell your coding agent: it reads the technical line below and tells you what to do next."
}

var errUsage = errors.New("see set-up-outside-services --help")

func (e *environment) dispatch(arguments []string) error {
	switch arguments[0] {
	case "backblaze":
		return runBackblaze(e, arguments[1:])
	case "cloudflare":
		return runCloudflare(e, arguments[1:])
	case "personal-token":
		return runPersonalToken(e, arguments[1:])
	case "secrets":
		if !stdinIsTerminal() {
			return errNoTerminal
		}
		return runSecrets(e, arguments[1:])
	case "save-a-key":
		if !stdinIsTerminal() {
			return errNoTerminal
		}
		return runPersonsSaveAKey(e, arguments[1:])
	case "lock-the-key-server", makeANewRecoveryBundleCommand:
		// The console password and the recovery passphrase show only in a
		// terminal the person watches.
		if !stdinIsTerminal() {
			return errNoTerminal
		}
		if arguments[0] == makeANewRecoveryBundleCommand {
			return e.withNoMoreArguments(arguments, runMakeANewRecoveryBundle)
		}
		return e.withNoMoreArguments(arguments, runLockTheKeyServer)
	}
	return fmt.Errorf("unknown command %q: %w", arguments[0], errUsage)
}

func (e *environment) withNoMoreArguments(arguments []string, command func(*environment) error) error {
	if len(arguments) > 1 {
		return fmt.Errorf("%s takes no arguments: %w", arguments[0], errUsage)
	}
	return command(e)
}

// environment holds what the commands use from outside: the repository,
// the vault, the terminal, and the providers' addresses. Tests replace them.
type environment struct {
	directory string
	home      string
	// person is the person's account name on the key server, which names the
	// person's own Cloudflare tokens.
	person string
	// owner is the person's account when the command runs as root for the
	// coding agent, so each file it writes in the person's home stays the
	// person's; nil when the person runs it.
	owner *fileOwner
	// forTheCodingAgent says the coding agent runs the command: the keys
	// come on standard input and nothing asks a question.
	forTheCodingAgent bool
	// commandLine names the run, such as set-up-outside-services backblaze,
	// in commit messages and the results file.
	commandLine      string
	out              io.Writer
	vault            vault
	prompt           func(label string) (string, error)
	promptJSON       func(label string) (string, error)
	confirm          func(label string) (string, error)
	b2AuthorizeURL   string
	cloudflareAPIURL string
	// providerGuideAPIAddresses, the only addresses that get the person's
	// server provider token.
	providerGuideAPIAddresses []string
	// signingAPIAddresses, the same for each way of signing requests.
	signingAPIAddresses map[string]*regexp.Regexp
	now                 func() time.Time
	// runMMHotlineStatusPageSetUp runs `mmhotline status-page set-up`.
	runMMHotlineStatusPageSetUp func(accountID, hostName, token string) (statusPageSetUp, error)
	// writeProxyFile installs a token in the key server's API proxy, as root.
	writeProxyFile func(request proxyFileRequest) error
	clearScreen    func()
	// The outside addresses of the first-time and key checks: IANA's RDAP
	// bootstrap file, GitHub's API, the registry the apps' images come from,
	// and Stripe's API.
	rdapBootstrapURL     string
	githubAPIURL         string
	containerRegistryURL string
	stripeAPIURL         string
	// readRootFile reads a file of the key server that only root reads, through
	// sudo; setUpThePhoneCode runs the key server's phone-code setup as root.
	readRootFile      func(path string) ([]byte, error)
	setUpThePhoneCode func(emergencyCodesPath string) error
	// replaceEmergencyCodes gives the key server's phone code new emergency codes,
	// one per line, as root; the phone's secret stays.
	replaceEmergencyCodes func(codes string) error
	// keyServerIsLocked says the key server playbook's lock stage ran on this key server.
	keyServerIsLocked func() bool
	// keyServerName is this key server's name, such as key02: its host name,
	// which the key server role sets from the inventory.
	keyServerName string
	// resultsFile is the results file the coding agent reads, and
	// backupWriteKeyFile keeps the backup write key for the bundle's upload.
	resultsFile        string
	backupWriteKeyFile string
	// writeFileAsRoot and removeFileAsRoot change a file only root may
	// change, through sudo.
	writeFileAsRoot  func(path string, mode os.FileMode, content []byte) error
	removeFileAsRoot func(path string) error
	// bundleStore replaces the recovery bundle's MMX vault in a test.
	bundleStore vault
	// replaceKeys names the keys a rotation replaces: B2 key pairs by their
	// key ID's vault name, Cloudflare's by --replace-key's names.
	replaceKeys map[string]bool
	// deleteOldKeysAtOnce deletes a replaced key's old key without waiting
	// for the servers' run, after a break-in.
	deleteOldKeysAtOnce bool
	// git runs git in the systems repository, through the production key's
	// agent socket, which reaches the main copy.
	git func(arguments ...string) (string, error)
	// httpClient overrides defaultHTTPClient in tests that use local TLS stand-ins.
	httpClient *http.Client
	// inTheCodingAgentsCheckout says the systems repository is the coding
	// agent's checkout on the key server, which the person's account reaches
	// only through sudo.
	inTheCodingAgentsCheckout bool

	interruptMutex    sync.Mutex
	inCriticalSection bool
	interrupted       bool
	// valueOnScreen is true while a secret shows on the screen, such as the
	// recovery passphrase, so Ctrl-C clears the screen before it stops.
	valueOnScreen bool
	// folderToRemoveOnStop holds a secret only while the command runs, such
	// as a new recovery bundle's passphrase, so Ctrl-C removes it.
	folderToRemoveOnStop string
}

// The accounts that must never run this command: the coding agent, so it
// never sees a key, and the button and root accounts, which are not a person.
var accountsThatMayNotRun = []string{"coding-agent", "servers-mmx", "root"}

// newEnvironment is the person's own run, in their own key server account.
func newEnvironment(out io.Writer) (*environment, error) {
	current, err := user.Current()
	if err != nil {
		return nil, err
	}
	for _, name := range accountsThatMayNotRun {
		if current.Username == name {
			return nil, fmt.Errorf("this command runs only in the person's own account, never as %s. The person runs it in their own key server terminal, where its prompts keep every key away from the coding agent. The coding agent runs set-up-outside-services from-the-coding-agent", name)
		}
	}
	e := defaultEnvironment(out)
	e.home, e.person = current.HomeDir, current.Username
	if e.keyServerName, err = keyServerName(); err != nil {
		return nil, err
	}
	e.useTheCodingAgentsCheckout()
	e.handleInterrupts()
	return e, nil
}

// keyServerName is this key server's name, such as key01: its host name up
// to the first dot. The recovery bundle's commits and screens name it.
func keyServerName() (string, error) {
	host, err := os.Hostname()
	if err != nil {
		return "", err
	}
	name, _, _ := strings.Cut(host, ".")
	return name, nil
}

// defaultEnvironment is the key server's real environment, without the person.
func defaultEnvironment(out io.Writer) *environment {
	return &environment{
		out:                         out,
		prompt:                      readHiddenLine,
		promptJSON:                  readHiddenJSON,
		confirm:                     readVisibleLine,
		b2AuthorizeURL:              b2AuthorizeURL,
		cloudflareAPIURL:            cloudflareAPIURL,
		providerGuideAPIAddresses:   providerGuideAPIAddresses,
		signingAPIAddresses:         signingAPIAddresses,
		now:                         time.Now,
		runMMHotlineStatusPageSetUp: runMMHotlineStatusPageSetUp,
		writeProxyFile:              writeProxyFileWithSudo,
		clearScreen:                 clearTerminal,
		rdapBootstrapURL:            "https://data.iana.org/rdap/dns.json",
		githubAPIURL:                "https://api.github.com",
		containerRegistryURL:        "https://ghcr.io",
		stripeAPIURL:                "https://api.stripe.com",
		readRootFile:                readRootFileWithSudo,
		setUpThePhoneCode:           setUpThePhoneCodeWithSudo,
		replaceEmergencyCodes:       replaceEmergencyCodesWithSudo,
		keyServerIsLocked:           func() bool { return keyServerIsLockedAt(keyServerLockedFile, keyServerRootLoginBeforeTheLockFile) },
		resultsFile:                 setupResultsFile,
		backupWriteKeyFile:          backupWriteKeyFile,
		writeFileAsRoot:             writeFileAsRootWithSudo,
		removeFileAsRoot:            removeFileAsRootWithSudo,
	}
}

// named names the running command, such as set-up-outside-services
// backblaze, for its commit messages and the results file.
func (e *environment) named(command string) {
	e.commandLine = "set-up-outside-services " + command
	if e.forTheCodingAgent {
		e.commandLine = "set-up-outside-services " + fromTheCodingAgentCommand + " " + command
	}
}

func (e *environment) client() *http.Client {
	return resolveHTTPClient(e.httpClient)
}

func (e *environment) say(format string, values ...any) {
	fmt.Fprintf(e.out, format+"\n", values...)
}

// show prints a screen's text as it is, ending its last line.
func (e *environment) show(text string) {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	fmt.Fprint(e.out, text)
}

// useTheCodingAgentsCheckout makes every command work in the key server's one
// working copy of the systems repository, the coding agent's checkout,
// where the key server's bootstrap made the vault, whatever folder the command
// starts in: MMX runs as root with the
// key server's vault passphrase file, and git runs as coding-agent with the
// production key's relay socket, so a push reaches the main copy and every file
// stays coding-agent's own. The person keeps no checkout on the key server.
func (e *environment) useTheCodingAgentsCheckout() {
	e.directory = codingAgentCheckout
	e.vault = mmxVault{directory: codingAgentCheckout, asRoot: true}
	e.git = gitAsTheCodingAgent(codingAgentCheckout)
	e.inTheCodingAgentsCheckout = true
}

// readRepositoryFile reads a file of the systems repository. In the coding
// agent's checkout it reads as the coding agent, through sudo. Reason: the
// command may run as root, and the coding agent owns the checkout, so a
// symbolic link there must reach only what the coding agent may read itself.
func (e *environment) readRepositoryFile(name string) ([]byte, error) {
	path := filepath.Join(e.directory, name)
	if e.inTheCodingAgentsCheckout {
		return readFileAsTheCodingAgent(path)
	}
	return os.ReadFile(path)
}

// writeRepositoryFile replaces a file of the systems repository. In the
// coding agent's checkout it writes as the coding agent, through sudo, so
// the file stays the coding agent's own and a symbolic link there reaches
// only what the coding agent may write itself.
func (e *environment) writeRepositoryFile(name string, content []byte) error {
	path := filepath.Join(e.directory, name)
	if !e.inTheCodingAgentsCheckout {
		return os.WriteFile(path, content, 0o644)
	}
	command := exec.Command("sudo", "-n", "-u", codingAgentAccount, "sh", "-c", `cat > "$1.new" && mv -f -- "$1.new" "$1"`, "sh", path)
	command.Stdin = bytes.NewReader(content)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("writing %s failed: %s", path, firstLine(string(output), err))
	}
	return nil
}

// repositoryHas says whether the systems repository holds a file.
func (e *environment) repositoryHas(name string) bool {
	if e.inTheCodingAgentsCheckout {
		return exec.Command("sudo", "-n", "-u", codingAgentAccount, "test", "-e", filepath.Join(e.directory, name)).Run() == nil
	}
	_, err := os.Stat(filepath.Join(e.directory, name))
	return err == nil
}

const sayTheCodingAgentCarriesOn = "This command finished. Your coding agent carries on by itself: it checks the result with mmx secrets usage, which lists names only."

// handleInterrupts lets Ctrl-C stop the command at once, except in a
// critical section, such as between a provider issuing a key and the vault
// saving it. There the command first finishes the step, or revokes the new
// key, so nothing is left half done.
func (e *environment) handleInterrupts() {
	screen := e.out
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for range signals {
			e.interruptMutex.Lock()
			if e.inCriticalSection {
				e.interrupted = true
				e.interruptMutex.Unlock()
				fmt.Fprintln(screen, "\nStopping once the step under way is finished.")
				continue
			}
			// The lock stays held until the exit, so the command cannot
			// enter a critical section, such as an upload, while this stop
			// removes its folder.
			clear, folder := e.valueOnScreen, e.folderToRemoveOnStop
			restoreTerminal()
			if clear {
				e.clearScreen()
			}
			if folder != "" {
				os.RemoveAll(folder)
			}
			fmt.Fprintln(screen, "\nStopped. A rerun continues where this run stopped.")
			os.Exit(130)
		}
	}()
}

func (e *environment) enterCriticalSection() {
	e.interruptMutex.Lock()
	e.inCriticalSection = true
	e.interruptMutex.Unlock()
}

func (e *environment) leaveCriticalSection() {
	e.interruptMutex.Lock()
	e.inCriticalSection = false
	stop := e.interrupted
	e.interruptMutex.Unlock()
	if stop {
		fmt.Fprintln(e.out, "Stopped after the step under way was finished. A rerun continues where this run stopped.")
		os.Exit(130)
	}
}

func (e *environment) stopIfInterrupted() error {
	e.interruptMutex.Lock()
	defer e.interruptMutex.Unlock()
	if e.interrupted {
		return errors.New("interrupted. A rerun continues where this run stopped")
	}
	return nil
}

// removeOnStop names the folder Ctrl-C removes before the command stops;
// "" removes none.
func (e *environment) removeOnStop(folder string) {
	e.interruptMutex.Lock()
	e.folderToRemoveOnStop = folder
	e.interruptMutex.Unlock()
}

func (e *environment) setValueOnScreen(on bool) {
	e.interruptMutex.Lock()
	e.valueOnScreen = on
	e.interruptMutex.Unlock()
}

// clearValueFromScreen clears the screen and its scrollback once a shown
// secret is no longer needed there.
func (e *environment) clearValueFromScreen() {
	e.clearScreen()
	e.setValueOnScreen(false)
}

func trimPeriod(text string) string {
	for len(text) > 0 && text[len(text)-1] == '.' {
		text = text[:len(text)-1]
	}
	return text
}
