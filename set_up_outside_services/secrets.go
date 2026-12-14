package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The secrets step walks every vault key that a person must type, because
// only an outside company's website gives its value, and makes every
// missing key that nobody needs to see. Then it commits and pushes the
// vault itself, signed with the key server's production key, from the key server's
// checkout of the systems repository. The person starts it from the laptop
// with ssh key01-secrets: the values pass only through the hidden prompts
// and MMX's standard input, never through the coding agent.

// secretKind says where a vault key's value comes from.
type secretKind int

const (
	// typedSecret: the person makes it on a website and pastes it.
	typedSecret secretKind = iota
	// randomSecret: nobody needs to see it. hexLength > 0 makes it as that
	// many hexadecimal characters, for a reader that needs hex.
	randomSecret
	// consolePasswordSecret: the servers' shared root console password. The
	// step makes it, shows it once for the password manager, and saves only
	// its hash.
	consolePasswordSecret
)

type secretPlan struct {
	Key         string
	Kind        secretKind
	What        string // shown to the person, such as "the Pushover application's token"
	Why         string
	Where       string // where the person makes it: a page link and the clicks
	Length      int    // randomSecret: mmx secrets add-random --length
	HexLength   int
	Base64Bytes int // randomSecret: standard base64 of this many random non-zero bytes (e.g. 32 for WireGuard PSK)
	// App and Variable name an app's secret from an outside service, which
	// save-a-key checks with CheckedWith, and secrets shows with its Steps.
	App, Variable string
	Staging       bool
	Steps         []string
	CheckedWith   string
}

const triageCredentialKey = "mmhotline_triage_agent_credential"

// triageSubscriptionTokenWhere is where the person makes the subscription
// token. The token is billed to that person's Claude plan, lasts one year,
// and stops working when that person's account is removed.
const triageSubscriptionTokenWhere = "your own terminal, on a computer where Claude Code is signed in to your Claude account: run claude setup-token and copy the token it prints. It is billed to your Claude plan, lasts one year, and stops working when your account is removed. MMHotline warns you before it expires."

const triageOpenAIAPIKeyWhere = "https://platform.openai.com/api-keys, Create new secret key."

const triageGeminiAPIKeyWhere = "https://aistudio.google.com/app/api-keys, Create API key, then click Set up billing next to the key. The key works on the free tier too, but free-tier use can be logged for Google's training data and hits rate limits during an incident."

const triageGrokAPIKeyWhere = "https://console.x.ai, API Keys, Create API key. Add API credits and check in xAI Console Billing and Data Sharing settings that data sharing is turned off so your server logs stay out of xAI's training data."

const triageCodexAccessTokenWhere = "your ChatGPT Business or Enterprise workspace, on its Access tokens page: create a Codex access token and pick its end date, up to 90 days away. Choose the longest end date the workspace allows."

// triageChatGPTSignInLimit is MMHotline's limit on the auth.json text
// (triage_agent.credential for chatgpt_sign_in): 64 KiB. MMHotline refuses
// a longer value, so this step refuses it first.
const triageChatGPTSignInLimit = 64 * 1024

// triageChoice is what the person chose for the triage credential, which
// the closing message turns into settings for the coding agent.
type triageChoice struct {
	askedCodingAgent string
	credentialType   string
	expiresOn        string
}

// askTriageCodingAgent finds out which coding agent runs the triage agent:
// from triage_agent_coding_agent in mmx_project_settings.yml when it says,
// otherwise by asking. The boolean reports whether the answer came from the
// prompt rather than mmx_project_settings.yml.
func (e *environment) askTriageCodingAgent(settings systemSettings) (string, bool, error) {
	switch settings.Vars.TriageAgentCodingAgent {
	case "claude_code", "codex", "gemini", "grok":
		return settings.Vars.TriageAgentCodingAgent, false, nil
	}
	for {
		answer, err := e.confirm("  triage_agent_coding_agent in mmx_project_settings.yml does not say which coding agent the triage agent uses. Type claude_code, codex, gemini, or grok, or press Enter for claude_code: ")
		if err != nil {
			return "", false, err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "claude_code", "claude", "claude code":
			return "claude_code", true, nil
		case "codex":
			return "codex", true, nil
		case "gemini", "agy", "antigravity":
			return "gemini", true, nil
		case "grok", "xai":
			return "grok", true, nil
		}
		e.say("  Type claude_code, codex, gemini, or grok.")
	}
}

// triageWhere is where the person makes each kind of credential.
func triageWhere(codingAgent, credentialType, apiKeyWhere string) string {
	switch {
	case credentialType == "subscription_token":
		return triageSubscriptionTokenWhere
	case credentialType == "access_token":
		return triageCodexAccessTokenWhere
	case codingAgent == "codex":
		return triageOpenAIAPIKeyWhere
	case codingAgent == "gemini":
		return triageGeminiAPIKeyWhere
	case codingAgent == "grok":
		return triageGrokAPIKeyWhere
	}
	return apiKeyWhere
}

// askAccessTokenEndDate asks for the access token's end date, which is not
// a secret, and checks its form: YYYY-MM-DD, after today.
func (e *environment) askAccessTokenEndDate() (string, error) {
	for {
		answer, err := e.confirm("  The access token's end date, as ChatGPT showed it when you made the token, written YYYY-MM-DD, such as 2027-02-06: ")
		if err != nil {
			return "", err
		}
		answer = strings.TrimSpace(answer)
		date, parseErr := time.Parse("2006-01-02", answer)
		switch {
		case parseErr != nil:
			e.say("  Write the date as YYYY-MM-DD, such as 2027-02-06.")
		case !date.After(e.now()):
			e.say("  That date has passed. Make a new access token with a later end date, then type its end date.")
		default:
			return answer, nil
		}
	}
}

// shellQuote wraps s in POSIX single quotes so a printed rm command is safe
// even if the path holds spaces or shell metacharacters.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// readChatGPTSignIn asks for the path of the auth.json file on this
// key server and returns its content unchanged. It never prints the content.
func (e *environment) readChatGPTSignIn() (string, error) {
	keyServer := e.keyServerName
	if keyServer == "" {
		keyServer = "key01"
	}
	e.say("  Make the sign-in on your own computer, in a new empty folder used only for MMHotline, with a ChatGPT account that has no connected apps, because the agent can reach that account's connected apps, then copy auth.json into a fresh private temporary folder on this key server:")
	e.say("      export CODEX_HOME=\"$(mktemp -d)\"")
	e.say("      codex login")
	e.say("      KEY_SERVER_DIR=\"$(ssh %s 'mktemp -d')\"", keyServer)
	e.say("      scp \"$CODEX_HOME/auth.json\" \"%s:$KEY_SERVER_DIR/auth.json\"", keyServer)
	e.say("      echo \"$KEY_SERVER_DIR/auth.json\"")
	e.say("  Never use this copy anywhere else, and never run codex logout on it: that would end MMHotline's sign-in too. Your own Codex sign-in is separate and keeps working.")
	for {
		answer, err := e.confirm("  Type the path of that auth.json file on this key server (its content is not shown), or press Enter to leave it for later: ")
		if err != nil {
			return "", err
		}
		path := strings.TrimSpace(answer)
		if path == "" {
			return "", nil
		}
		if path == "~" || strings.HasPrefix(path, "~/") {
			path = filepath.Join(e.home, strings.TrimPrefix(path, "~"))
		}
		content, readErr := os.ReadFile(path)
		switch {
		case readErr != nil:
			e.say("  I could not read %s on this key server. Check the path.", path)
		case len(content) > triageChatGPTSignInLimit:
			e.say("  That file is longer than 64 KiB, which MMHotline refuses. Check that it is the auth.json file that codex login made.")
		case !json.Valid(content):
			e.say("  That file is not valid JSON. Check that it is the auth.json file that codex login made.")
		default:
			e.say("  Read the file. Now delete both temporary copies: on your own computer run rm -rf \"$CODEX_HOME\" && unset CODEX_HOME, and on this key server run rm -f -- %s (and remove its temporary folder if you made one). Do not run codex logout.", shellQuote(path))
			return string(content), nil
		}
	}
}

// askTriageCredentialType asks which kind of credential the person has for
// the coding agent, and returns the credential_type value for
// mmhotline_settings.yml. An API key is the default: it belongs to the
// company account, so it keeps working when a person leaves, and it has no
// renewal.
func (e *environment) askTriageCredentialType(codingAgent string) (string, error) {
	if codingAgent == "gemini" {
		e.say("  Gemini (Antigravity CLI, agy) uses a Gemini API key. It belongs to your company's Google project, keeps working when a person leaves, and has no renewal.")
		return "api_key", nil
	}
	if codingAgent == "grok" {
		e.say("  Grok uses an xAI API key. It belongs to your company's account at xAI, keeps working when a person leaves, and has no renewal.")
		return "api_key", nil
	}
	if codingAgent == "codex" {
		e.say("  Codex accepts three kinds of credential:")
		e.say("  - An OpenAI API key. Recommended. It belongs to your company's account at OpenAI, keeps working when a person leaves, never expires, and has its own usage limits, so the triage agent still runs at 3 a.m. after a busy day.")
		e.say("  - A Codex access token, from a ChatGPT Business or Enterprise workspace. You pick its end date, up to 90 days away. MMHotline reminds the administrators 30 and 7 days before that date. It shares the workspace's usage limits.")
		e.say("  - A ChatGPT sign-in, for any other ChatGPT plan: the auth.json file that signing in to Codex once makes. It shares the plan's usage limits, and it stops working if anything else uses the same sign-in.")
		for {
			answer, err := e.confirm("  Which one do you have? Type key, token, or sign-in, or press Enter for key: ")
			if err != nil {
				return "", err
			}
			switch strings.ToLower(strings.TrimSpace(answer)) {
			case "", "key", "api key", "api_key":
				return "api_key", nil
			case "token", "access token", "access_token":
				return "access_token", nil
			case "sign-in", "sign in", "signin", "chatgpt_sign_in", "chatgpt sign-in":
				return "chatgpt_sign_in", nil
			}
			e.say("  Type key, token, or sign-in.")
		}
	}
	e.say("  Claude Code accepts two kinds of credential:")
	e.say("  - An Anthropic API key. It belongs to your company's account at Anthropic, keeps working when a person leaves, and has no renewal. Recommended for a small team.")
	e.say("  - A person's Claude subscription token. It is billed to that person's plan, lasts one year, and stops working when that person leaves.")
	for {
		answer, err := e.confirm("  Which one do you have? Type key for an API key, or subscription for a subscription token, or press Enter for key: ")
		if err != nil {
			return "", err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "key", "api key", "api_key":
			return "api_key", nil
		case "subscription", "subscription token", "subscription_token":
			return "subscription_token", nil
		}
		e.say("  Type key or subscription.")
	}
}

// madeElsewhere names the command or setup step that makes each vault key this
// step leaves alone, so the summary can say where a missing one comes from.
func madeElsewhere(key string) string {
	switch {
	case strings.HasSuffix(key, "_cloudflare_tunnel_token"), strings.HasPrefix(key, "uploads_r2_"),
		strings.HasPrefix(key, "mmhotline_status_page_r2_"), key == "mmhotline_down_alarm_cloudflare_api_token",
		strings.Contains(key, "_R2_"):
		return "set-up-outside-services cloudflare"
	case strings.Contains(key, "_b2_"), strings.HasPrefix(key, "mmhotline_backup_"):
		return "set-up-outside-services backblaze"
	case key == "mmx_vault_passphrase", key == "key_server_laptop_wireguard_preshared_keys":
		return "your coding agent, when it set up your key server"
	case strings.HasPrefix(key, "database_moving_in_"):
		return "Move a database into the Stack, only while a database moves in"
	}
	return ""
}

// providerTokenPages are where each provider guide's provider makes an API
// token, by the guide's API address.
var providerTokenPages = map[string]string{
	"https://api.hetzner.cloud/v1/":    "https://console.hetzner.com/projects, then your project, Security, API tokens, Generate API token (Read & Write)",
	"https://api.digitalocean.com/v2/": "https://cloud.digitalocean.com/account/api/tokens, Generate New Token",
	"https://api.vultr.com/v2/":        "https://my.vultr.com/settings/#settingsapi, then Personal Access Tokens or a sub-account's API key",
	"https://api.scaleway.com/":        "https://console.scaleway.com/iam/api-keys, Generate an API key for the application util01-restore",
}

// secretsPlan lists the keys this step makes, from the settings: the typed
// keys first, then the apps' keys, then the random keys.
func secretsPlan(s systemSettings) []secretPlan {
	providerPage := providerTokenPages[s.Vars.KeyServerProviderAPIURL]
	util01What := "util01's own server provider token"
	util01Where := ". Give it the permissions your provider guide names for util01's restore token, and name it util01 restore drill."
	if method, signs := requestSigningMethods[s.Vars.KeyServerProviderAPIAuthentication]; signs {
		// The link fills in util01's access rules; the guide gives the name.
		providerPage = method.util01TokenPage
		util01What = "util01's own server provider credential"
		util01Where = ". Name it as your provider guide says for util01's credential."
	}
	if providerPage == "" {
		providerPage = "your server provider's API token page, as your provider guide gives it"
	}
	plan := []secretPlan{
		{Key: "util01_provider_api_token", Kind: typedSecret, What: util01What,
			Why:   "util01 creates and deletes the weekly restore drill's server with it. It belongs to the account, not to you, so the drill keeps working when someone leaves.",
			Where: providerPage + util01Where},
		{Key: "pushover_application_token", Kind: typedSecret, What: "the Pushover application's API token",
			Why:   "MMHotline and MMWatchdog send every alert to your phones with it.",
			Where: "https://pushover.net/apps, then your application: copy its API Token/Key."},
		{Key: "mmwatchdog_pushover_user_or_group_key", Kind: typedSecret, What: "the Pushover delivery group's key",
			Why:   "The hub-outage alerters alert everyone in the group if util01 goes silent.",
			Where: "https://pushover.net/groups, then your group: copy its group key."},
		{Key: "mmhotline_triage_agent_credential", Kind: typedSecret, What: "the triage agent's key",
			Why:   "The triage agent investigates each alert with it, at any hour. Its work is billed to this key's account.",
			Where: "https://console.anthropic.com/settings/keys, Create Key."},
		{Key: "container_registry_read_only_token", Kind: typedSecret, What: "the registry's read-only token",
			Why:   "Your servers download your app's images with it. It can only read, so a broken-into server cannot replace an image.",
			Where: "https://github.com/settings/tokens/new?scopes=read:packages&description=" + s.ProjectName + "+servers+read+images, a classic token with read:packages only. Your coding agent sets container_registry_read_only_username, which is not a secret, to the account that owns it."},
	}
	plan = append(plan, secretPlan{Key: consolePasswordVaultKey, Kind: consolePasswordSecret, What: "the servers' shared root console password",
		Why: "Every server lets root log in with it at your server provider's web console, the way in when SSH and the private network fail. SSH never accepts it. The vault keeps only its hash."})
	var apps []string
	for name := range s.Vars.Apps {
		apps = append(apps, name)
	}
	sort.Strings(apps)
	environments := []string{""}
	if s.hasStagingServer {
		environments = append(environments, "staging_")
	}
	// The apps' secrets: the ones from outside services after the typed
	// keys, the ones the setup makes with the random keys.
	var appSecrets []secretPlan
	for _, environment := range environments {
		for _, name := range apps {
			app := s.Vars.Apps[name]
			for _, variable := range app.SecretsFromVault.names() {
				if variable == app.ProductionUploadsR2KeyVariables.AccessKeyID || variable == app.ProductionUploadsR2KeyVariables.SecretAccessKey {
					continue
				}
				what := name + "'s " + variable
				if environment != "" {
					what = name + "'s " + variable + " on staging01"
				}
				secret := app.SecretsFromVault[variable]
				item := secretPlan{Key: environment + name + "_" + variable, Kind: randomSecret, What: what, Length: 64}
				if secret.WhereTheValueComesFrom == secretFromAnOutsideService {
					item = secretPlan{Key: item.Key, Kind: typedSecret, What: what, Why: secret.WhatItIsFor, Where: strings.Join(secret.StepsToGetIt, " "),
						App: name, Variable: variable, Staging: environment != "", Steps: secret.StepsToGetIt, CheckedWith: secret.CheckedWith}
				}
				appSecrets = append(appSecrets, item)
			}
		}
	}
	for _, item := range appSecrets {
		if item.Kind == typedSecret {
			plan = append(plan, item)
		}
	}
	for _, item := range appSecrets {
		if item.Kind == randomSecret {
			plan = append(plan, item)
		}
	}
	random := []secretPlan{
		{Key: "pg_auto_failover_autoctl_node_password", What: "the failover monitor's login"},
		{Key: "pg_auto_failover_replication_password", What: "the database replicas' login"},
		{Key: "pgbackrest_repository_cipher_passphrase", What: "production's backup passphrase",
			Why: "pgBackRest encrypts every backup with it. The recovery bundle keeps a copy."},
		{Key: "mmhotline_signing_secret_of_the_fleet_hub", What: "the fleet hub's signing secret",
			Why: "The fleet hub signs MMWatchdog's alerts with it, so MMHotline takes alerts only from your servers.", HexLength: 64},
		{Key: "wireguard_preshared_key", What: "the servers' WireGuard preshared key",
			Why: "Every server and key server mixes this 256-bit symmetric key into its WireGuard handshakes.", Base64Bytes: 32},
	}
	for _, environment := range environments {
		for _, name := range apps {
			random = append(random, secretPlan{Key: environment + name + "_database_password", What: name + "'s database password"})
		}
	}
	for _, item := range random {
		item.Kind = randomSecret
		if item.Length == 0 {
			item.Length = 32
		}
		plan = append(plan, item)
	}
	return plan
}

func runSecrets(e *environment, arguments []string) error {
	e.named("secrets")
	flags := flag.NewFlagSet("secrets", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	replace := flags.String("replace", "", "")
	if err := flags.Parse(arguments); err != nil || flags.NArg() > 0 {
		return fmt.Errorf("secrets takes only --replace KEY: %w", errUsage)
	}
	// Each key only a person gives is its own step in the results file, as
	// save-a-key records it, so the coding agent sees the same after either.
	return e.asStep("", func(map[string]string) (string, error) { return "", e.saveSecrets(*replace) })
}

func (e *environment) saveSecrets(replace string) error {
	settings, err := readSystemSettings(e.readRepositoryFile)
	if err != nil {
		return err
	}
	if err := settings.checkAppSecrets(); err != nil {
		return err
	}
	plan := secretsPlan(settings)
	if replace != "" {
		found := false
		for _, item := range plan {
			found = found || item.Key == replace
		}
		if !found {
			if where := madeElsewhere(replace); where != "" {
				return fmt.Errorf("%s is made by %s, not by this step", replace, where)
			}
			return fmt.Errorf("%s is not a key this step makes. It makes: %s", replace, planKeys(plan))
		}
	}
	saved, err := e.beginAccountChange(settings)
	if err != nil {
		return err
	}
	missingList, err := e.vault.missing()
	if err != nil {
		return err
	}
	missing := map[string]bool{}
	for _, key := range missingList {
		missing[key] = true
	}
	e.say("%s", e.style().heading("Vault secrets"))
	e.sayDim("", "Saves missing vault secrets: website keys at hidden prompts, plus generated random values.")
	e.sayDim("", "The console password comes with lock-the-key-server (or --replace %s). Your coding agent never sees a value.", consolePasswordVaultKey)
	var made, later, kept []string
	var triageChoices []triageChoice
	randomHeaderPrinted := false
	for _, item := range plan {
		if err := e.stopIfInterrupted(); err != nil {
			return err
		}
		// --replace enters its one key, and asks for nothing else.
		wanted := item.Key == replace || (replace == "" && missing[item.Key])
		if item.Kind == consolePasswordSecret && item.Key != replace {
			// lock-the-key-server makes it at the setup, in the person's own window.
			wanted = false
		}
		if !wanted {
			if saved.names[item.Key] {
				kept = append(kept, item.Key)
			}
			continue
		}
		var value string
		switch item.Kind {
		case typedSecret:
			e.section("%s (%s)", capitalize(item.What), item.Key)
			e.sayDim("  ", "Why: %s", item.Why)
			var choice triageChoice
			isTriage := item.Key == triageCredentialKey
			if isTriage {
				codingAgent, askedAgent, askErr := e.askTriageCodingAgent(settings)
				if askErr != nil {
					return askErr
				}
				if askedAgent {
					choice.askedCodingAgent = codingAgent
				}
				if choice.credentialType, askErr = e.askTriageCredentialType(codingAgent); askErr != nil {
					return askErr
				}
				item.Where = triageWhere(codingAgent, choice.credentialType, item.Where)
			}
			if isTriage && choice.credentialType == "chatgpt_sign_in" {
				content, readErr := e.readChatGPTSignIn()
				if readErr != nil {
					return readErr
				}
				if content == "" {
					e.sayUnchanged("  ", "Left for later. Run this step again when you have it.")
					later = append(later, item.Key)
					continue
				}
				if err := saved.save(item.Key, content); err != nil {
					return err
				}
				e.sayChanged("  ", "Saved as %s.", item.Key)
				made = append(made, item.Key)
				triageChoices = append(triageChoices, choice)
				continue
			}
			e.say("  Make it at %s", item.Where)
			if method, signs := requestSigningMethods[settings.Vars.KeyServerProviderAPIAuthentication]; signs && item.Key == "util01_provider_api_token" {
				if method.pastesAKeyFile {
					e.say("  Paste the key file's whole text, or press Enter to leave it for later.")
				} else {
					e.say("  Paste each value at its own prompt, or press Enter at the first to leave it for later.")
				}
				value, err = e.promptSignedProviderToken(method, "  ")
				break
			}
			value, err = e.prompt("  Paste it here (hidden), or press Enter to leave it for later: ")
			if errors.Is(err, errEmptyValue) {
				value, err = "", nil
			}
			if err == nil && isTriage && strings.TrimSpace(value) != "" {
				if choice.credentialType == "access_token" {
					if choice.expiresOn, err = e.askAccessTokenEndDate(); err != nil {
						return err
					}
				}
				triageChoices = append(triageChoices, choice)
			}
		case randomSecret:
			if err := saveRandomSecret(saved, item); err != nil {
				return err
			}
			if !randomHeaderPrinted {
				randomHeaderPrinted = true
				e.section("Generated random secrets (saved in vault)")
			}
			e.sayChanged("  ", "%s (%s)", item.Key, item.What)
			made = append(made, item.Key)
			continue
		case consolePasswordSecret:
			password, err := e.showANewConsolePassword(item)
			if err != nil {
				return err
			}
			if err := e.saveTheConsolePassword(saved, nil, password); err != nil {
				return err
			}
			made = append(made, item.Key)
			continue
		}
		if err != nil {
			return err
		}
		value = strings.TrimSpace(value)
		if value == "" {
			e.sayUnchanged("  ", "Left for later. Run this step again when you have it.")
			later = append(later, item.Key)
			continue
		}
		if strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("the value for %s has more than one line. Paste the one value only, then run this step again", item.Key)
		}
		_, checked := keyOnlyAPersonGives(settings, item.Key)
		notes := map[string]string{}
		if checked {
			if err := e.checkAKeyBeforeSaving(settings, item, value, notes); err != nil {
				return err
			}
		}
		if err := saved.save(item.Key, value); err != nil {
			return err
		}
		e.sayChanged("  ", "Saved as %s.", item.Key)
		made = append(made, item.Key)
		if checked {
			err := e.updateResults(func(r *setupResults) {
				r.setState(item.Key, stepDone)
				for key, value := range notes {
					r.ForTheCodingAgent[key] = value
				}
			})
			if err != nil {
				return err
			}
		}
	}
	var elsewhere, unknown []string
	inPlan := map[string]bool{}
	for _, item := range plan {
		inPlan[item.Key] = true
	}
	for _, key := range missingList {
		if inPlan[key] {
			continue
		}
		if where := madeElsewhere(key); where != "" {
			elsewhere = append(elsewhere, key+" (by "+where+")")
		} else {
			unknown = append(unknown, key)
		}
	}
	if err := e.finishVaultChange(saved, e.commandLine); err != nil {
		return err
	}
	e.section("Summary")
	if len(made) == 0 {
		e.sayUnchanged("  ", "Saved now: none")
	} else {
		e.say("  %s", e.style().bold(fmt.Sprintf("Saved now (%d):", len(made))))
		for _, key := range made {
			e.sayChanged("    ", "%s", key)
		}
	}
	if len(later) > 0 {
		e.say("  %s", e.style().bold(fmt.Sprintf("Left for later (%d):", len(later))))
		for _, key := range later {
			e.sayWarn("    ", "%s", key)
		}
	}
	if len(elsewhere) > 0 {
		e.say("  %s", e.style().bold(fmt.Sprintf("Made by another command (%d):", len(elsewhere))))
		for _, item := range elsewhere {
			e.sayUnchanged("    ", "%s", item)
		}
	}
	if len(unknown) > 0 {
		e.say("  %s", e.style().bold(fmt.Sprintf("Read by playbooks, not made here (%d):", len(unknown))))
		for _, key := range unknown {
			e.sayWarn("    ", "%s (ask your coding agent where it comes from)", key)
		}
	}
	for _, choice := range triageChoices {
		e.say("")
		if choice.askedCodingAgent != "" {
			e.sayWarn("", "Tell your coding agent to set triage_agent_coding_agent: %s in mmx_project_settings.yml and keep only that agent's entry in software_outside_the_distribution.yml.", choice.askedCodingAgent)
		}
		if choice.expiresOn != "" {
			e.sayWarn("", "Tell your coding agent to set credential_type: %s and credential_expires_on: %q under triage_agent in mmhotline_settings.yml. Neither setting is a secret, so your coding agent writes them.", choice.credentialType, choice.expiresOn)
			continue
		}
		e.sayWarn("", "Tell your coding agent to set credential_type: %s under triage_agent in mmhotline_settings.yml. That setting is not a secret, so your coding agent writes it.", choice.credentialType)
	}
	e.say("")
	e.say(sayTheCodingAgentCarriesOn)
	return nil
}

func planKeys(plan []secretPlan) string {
	var keys []string
	for _, item := range plan {
		keys = append(keys, item.Key)
	}
	return strings.Join(keys, ", ")
}

// saveRandomSecret makes one random vault secret. A key the recovery bundle
// copies is made here and handed to MMX, so the bundle gets it too; the
// others are made inside MMX, so their value never passes through here.
func saveRandomSecret(saved *savedKeys, item secretPlan) error {
	if !copiedIntoTheBundle[item.Key] {
		return saveRandom(saved, item.Key, item.Length, item.HexLength, item.Base64Bytes)
	}
	value, err := randomText(item.Length)
	if err != nil {
		return err
	}
	return saved.save(item.Key, value)
}

// randomText makes length random letters and digits.
func randomText(length int) (string, error) {
	const characters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	text := make([]byte, length)
	for i := range text {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(characters))))
		if err != nil {
			return "", err
		}
		text[i] = characters[n.Int64()]
	}
	return string(text), nil
}

// saveRandom makes a random value that nobody sees: MMX's add-random, or,
// for a reader that needs hexadecimal characters or standard base64 bytes
// (such as a 32-byte WireGuard preshared key), a value made here and handed
// to MMX on standard input.
func saveRandom(saved *savedKeys, key string, length, hexLength, base64Bytes int) error {
	if base64Bytes > 0 {
		random := make([]byte, base64Bytes)
		zero := make([]byte, base64Bytes)
		for {
			if _, err := rand.Read(random); err != nil {
				return err
			}
			if !bytes.Equal(random, zero) {
				break
			}
		}
		return saved.save(key, base64.StdEncoding.EncodeToString(random))
	}
	if hexLength == 0 {
		return saved.addRandom(key, length)
	}
	random := make([]byte, hexLength/2)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	return saved.save(key, hex.EncodeToString(random))
}

// consolePasswordItem is the password manager item that keeps the servers'
// shared root console password. The recovery bundle keeps the one
// lock-the-key-server makes too.
const consolePasswordItem = "Shared root console password"

// consolePasswordVaultKey keeps the password's hash, which the servers read.
const consolePasswordVaultKey = "shared_root_console_password_hash"

// consolePasswordLetters are lowercase letters that sit in the same place on
// the common keyboard layouts (QWERTY, QWERTZ, AZERTY): a provider's web
// console often cannot paste and may assume another layout than the
// person's.
const consolePasswordLetters = "bcdefghijklnoprstuvx"

// consolePasswordGroups is how many groups of five letters the password
// has. Four groups are 20 letters of the 20 above, about 86 bits (20 x
// log2 20): out of reach of guessing at a console, which only the provider
// account reaches, and of cracking the SHA-512 hash in /etc/shadow, while
// the person types it blind into a console that cannot paste. SSH never
// accepts it.
const consolePasswordGroups = 4

// newConsolePassword makes groups of five such letters, joined by hyphens,
// such as "kbdte-ronvx-...", so a person can read it off a screen and type
// it at a console.
func newConsolePassword() (string, error) {
	var groups []string
	for range consolePasswordGroups {
		group := make([]byte, 5)
		for i := range group {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(consolePasswordLetters))))
			if err != nil {
				return "", err
			}
			group[i] = consolePasswordLetters[n.Int64()]
		}
		groups = append(groups, string(group))
	}
	return strings.Join(groups, "-"), nil
}

// showANewConsolePassword makes the servers' shared root console password,
// shows it once for the team's password manager, and returns it once the
// person typed it back from there. Every way out clears the screen.
func (e *environment) showANewConsolePassword(item secretPlan) (string, error) {
	password, err := newConsolePassword()
	if err != nil {
		return "", err
	}
	e.say("")
	e.say("%s, saved as its hash in %s.", capitalize(item.What), item.Key)
	e.say("  Why: %s", item.Why)
	for {
		e.say("  Save it in your team's password manager as the item named %q, in place of any older one. It shows here once:", consolePasswordItem)
		e.setValueOnScreen(true)
		e.say("  ----")
		e.say("  %s", password)
		e.say("  ----")
		_, err := e.confirm("  Press Enter once it is saved. The screen is cleared then: ")
		e.clearValueFromScreen()
		if err != nil {
			return "", err
		}
		typed, err := e.prompt(fmt.Sprintf("  Type the password from the item %q (hidden), to check the saved copy: ", consolePasswordItem))
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(typed) == password {
			break
		}
		e.say("  That is not the password shown. It shows again; check the item in the password manager.")
	}
	e.say("  The password manager's copy matches.")
	return password, nil
}

// saveTheConsolePassword saves only the console password's hash in the
// vault, and the password itself in the recovery bundle when one is open.
func (e *environment) saveTheConsolePassword(saved, bundle *savedKeys, password string) error {
	hash, err := consolePasswordHash(password)
	if err != nil {
		return err
	}
	// The bundle first: the vault keeps only the hash.
	if bundle != nil {
		if err := bundle.save(bundleConsolePassword, password); err != nil {
			return err
		}
	}
	if err := saved.save(consolePasswordVaultKey, hash); err != nil {
		return err
	}
	e.say("  Saved only its hash as %s; the servers get it at their next MMX run.", consolePasswordVaultKey)
	return nil
}

// consolePasswordHash makes the SHA-512 crypt hash that MMX's user module
// writes to /etc/shadow (password_hash), with a random salt. Debian's
// openssl makes it: Go's standard library has no crypt, and the key server has
// openssl already. The password goes on standard input, never in arguments.
func consolePasswordHash(password string) (string, error) {
	command := exec.Command("openssl", "passwd", "-6", "-stdin")
	command.Stdin = strings.NewReader(password + "\n")
	var output, errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &output, &errorOutput
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("openssl passwd -6 failed: %s", firstLine(errorOutput.String(), err))
	}
	hash := strings.TrimSpace(output.String())
	if !strings.HasPrefix(hash, "$6$") || strings.ContainsAny(hash, " \n") {
		return "", errors.New("openssl passwd -6 printed something that is not a SHA-512 crypt hash")
	}
	return hash, nil
}

// consolePasswordMatchesHash says whether hash, from the vault, is the
// SHA-512 crypt hash of password, as /etc/shadow checks it: openssl hashes
// the password again with the hash's own salt. The password goes on
// standard input; the salt is not secret.
func consolePasswordMatchesHash(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[1] != "6" || parts[2] == "" {
		return false, fmt.Errorf("the vault's %s is not a SHA-512 crypt hash", consolePasswordVaultKey)
	}
	command := exec.Command("openssl", "passwd", "-6", "-salt", parts[2], "-stdin")
	command.Stdin = strings.NewReader(password + "\n")
	var output, errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &output, &errorOutput
	if err := command.Run(); err != nil {
		return false, fmt.Errorf("openssl passwd -6 failed: %s", firstLine(errorOutput.String(), err))
	}
	return strings.TrimSpace(output.String()) == hash, nil
}

// missing lists the keys the playbooks read that the vault lacks, as
// `mmx secrets usage --json` reports them. MMX exits 1 when a key is
// missing, which is the case this reads, so its JSON decides.
func (v mmxVault) missing() ([]string, error) {
	command := v.command("secrets", "usage", "--json")
	var output, errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &output, &errorOutput
	runErr := command.Run()
	var usage struct {
		Missing []string `json:"referenced_but_not_defined"`
	}
	if err := json.Unmarshal(output.Bytes(), &usage); err != nil {
		if runErr != nil {
			return nil, fmt.Errorf("mmx secrets usage failed: %s", firstLine(errorOutput.String(), runErr))
		}
		return nil, fmt.Errorf("mmx secrets usage printed something this command cannot read: %v", err)
	}
	return usage.Missing, nil
}

func (v mmxVault) addRandom(key string, length int, replace bool) error {
	arguments := []string{"secrets", "add-random", key, "--length", fmt.Sprint(length)}
	if replace {
		arguments = append(arguments, "--replace")
	}
	command := v.command(v.arguments(arguments...)...)
	var errorOutput bytes.Buffer
	command.Stdout, command.Stderr = &errorOutput, &errorOutput
	if err := command.Run(); err != nil {
		return fmt.Errorf("mmx secrets add-random %s failed: %s", key, firstLine(errorOutput.String(), err))
	}
	return nil
}
