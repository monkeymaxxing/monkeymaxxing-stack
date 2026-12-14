package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTopLevelHelpIsConciseAndGrouped(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{nil, {"--help"}, {"-h"}, {"help"}} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 0 {
			t.Fatalf("run(%v): exit %d, stderr %q", args, code, errOut.String())
		}
		if errOut.Len() != 0 {
			t.Errorf("run(%v): unexpected stderr %q", args, errOut.String())
		}
		text := out.String()
		lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
		if len(lines) > 35 {
			t.Errorf("run(%v): top-level help has %d lines, want <= 35:\n%s", args, len(lines), text)
		}
		for _, want := range []string{
			"Account setup:",
			"Key server and recovery:",
			"Automation and info:",
			"backblaze",
			"cloudflare",
			"secrets",
			"save-a-key KEY ",
			"lock-the-key-server",
			"make-a-new-recovery-bundle",
			"personal-token",
			"from-the-coding-agent",
			"<command> --help",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("run(%v): top-level help lacks %q:\n%s", args, want, text)
			}
		}
	}
}

func TestPerCommandHelpShowsFlagsAndDetails(t *testing.T) {
	t.Parallel()
	cases := []struct {
		command string
		wants   []string
	}{
		{"backblaze", []string{"--replace-key VAULT_KEY", "--delete-the-old-keys-at-once"}},
		{"cloudflare", []string{"--account-id ID", "--replace-key NAME", "--replace-every-key", "--delete-tokens-of-person NAME"}},
		{"secrets", []string{"--replace KEY", "shared_root_console_password_hash"}},
		{"save-a-key", []string{"container_registry_read_only_token"}},
		{"lock-the-key-server", []string{"recovery_bundle.age", "ssh key01-lock"}},
		{"make-a-new-recovery-bundle", []string{"recovery_bundle.age", "emergency codes"}},
		{"personal-token", []string{"--server-listing-path PATH", "--token-header NAME", "staging-access"}},
		{"from-the-coding-agent", []string{"random-secrets", "save-a-key KEY"}},
		{"version", []string{"version"}},
	}
	for _, c := range cases {
		for _, args := range [][]string{{c.command, "--help"}, {c.command, "-h"}, {"help", c.command}} {
			var out, errOut bytes.Buffer
			if code := run(args, &out, &errOut); code != 0 {
				t.Fatalf("run(%v): exit %d, stderr %q", args, code, errOut.String())
			}
			for _, want := range c.wants {
				if !strings.Contains(out.String(), want) {
					t.Errorf("run(%v): help output lacks %q:\n%s", args, want, out.String())
				}
			}
		}
	}

	var out, errOut bytes.Buffer
	if code := run([]string{"help", "no-such-command"}, &out, &errOut); code != 4 {
		t.Fatalf("help unknown command: exit %d, want 4", code)
	}
}

func TestCloudflareSuppressesShortLivedTokenChatterAndWarnsIfDeleteFails(t *testing.T) {
	t.Parallel()
	h := newHarness(t, true, true)
	if err := h.runCloudflare(); err != nil {
		t.Fatalf("cloudflare: %v\n%s", err, h.out)
	}
	out := h.out.String()
	for _, noisy := range []string{"Made the short-lived token", "Deleted the short-lived token"} {
		if strings.Contains(out, noisy) {
			t.Errorf("normal cloudflare output still contains internal short-lived token chatter %q:\n%s", noisy, out)
		}
	}

	// On a rerun where nothing changes, unchanged items collapse cleanly.
	h.out.Reset()
	if err := h.runCloudflare(); err != nil {
		t.Fatalf("rerun: %v\n%s", err, h.out)
	}
	rerunOut := h.out.String()
	for _, want := range []string{"· Unchanged (3):", "· Unchanged (2):", "· Login methods unchanged: One-time PIN, Passkeys."} {
		if !strings.Contains(rerunOut, want) {
			t.Errorf("cloudflare rerun output lacks collapsed unchanged summary %q:\n%s", want, rerunOut)
		}
	}

	// If deleting a short-lived token fails, the user MUST be warned.
	h2 := newHarness(t, false, false)
	h2.cloudflare.Failures["DELETE /accounts/"+testAccountID+"/tokens"] = "refuse"
	if err := h2.runCloudflare(); err != nil {
		t.Fatalf("cloudflare with delete failure: %v\n%s", err, h2.out)
	}
	if !strings.Contains(h2.out.String(), "! Deleting short-lived token") {
		t.Errorf("failed short-lived token deletion must emit a warning:\n%s", h2.out)
	}
}

func TestBackblazeRerunCollapsesUnchangedBuckets(t *testing.T) {
	t.Parallel()
	h := newHarness(t, true, true)
	if err := h.runBackblaze(); err != nil {
		t.Fatalf("backblaze: %v\n%s", err, h.out)
	}
	h.out.Reset()
	if err := h.runBackblaze(); err != nil {
		t.Fatalf("rerun: %v\n%s", err, h.out)
	}
	out := h.out.String()
	if !strings.Contains(out, "Unchanged buckets") ||
		!strings.Contains(out, "· acme-systems-backups (private, compliance lock 20d, 2 keys)") ||
		!strings.Contains(out, "· acme-mmhotline-backup (private, no lock, 1 key)") {
		t.Errorf("backblaze rerun did not collapse unchanged buckets:\n%s", out)
	}
}

func TestSecretsGroupsRandomSecretsAndFormatsMultiLineSummary(t *testing.T) {
	t.Parallel()
	h := newHarness(t, false, false)
	h.vault.referenced = []string{
		"pg_auto_failover_autoctl_node_password",
		"pg_auto_failover_replication_password",
		"pgbackrest_repository_cipher_passphrase",
		"shop_database_password",
		"apps_cloudflare_tunnel_token",
		"pgbackrest_b2_write_key_id",
	}
	h.secretsRepository()
	h.answerSecrets(nil, nil)
	if err := runSecrets(h.e, nil); err != nil {
		t.Fatalf("secrets: %v\n%s", err, h.out)
	}
	out := h.out.String()
	if strings.Count(out, "Generated random secrets (saved in vault)") != 1 {
		t.Errorf("want one grouped random secrets section:\n%s", out)
	}
	if strings.Contains(out, "a random value nobody needs to see") {
		t.Errorf("old per-secret random prose paragraph still present:\n%s", out)
	}
	for _, want := range []string{
		"Saved now (4):",
		"    ✓ pg_auto_failover_autoctl_node_password",
		"Made by another command (2):",
		"    · apps_cloudflare_tunnel_token (by set-up-outside-services cloudflare)",
		"    · pgbackrest_b2_write_key_id (by set-up-outside-services backblaze)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("secrets output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "; ") {
		t.Errorf("secrets summary still contains semicolon-joined list:\n%s", out)
	}
}

func TestFromTheCodingAgentSuppressesHumanOnboardingPreambles(t *testing.T) {
	t.Parallel()
	h := newHarness(t, false, true)
	code, b2Out, b2Err := h.fromTheCodingAgent(masterKeyID+"\n"+masterKey+"\n", "backblaze")
	if code != 0 {
		t.Fatalf("from-the-coding-agent backblaze: exit %d\n%s%s", code, b2Out, b2Err)
	}
	for _, humanOnly := range []string{"Backblaze B2 setup", "Your master key stays in memory", "See the buckets", "Your coding agent carries on"} {
		if strings.Contains(b2Out, humanOnly) {
			t.Errorf("from-the-coding-agent backblaze included human preamble %q:\n%s", humanOnly, b2Out)
		}
	}
	if !strings.Contains(b2Out, "✓ Signed in to Backblaze account") {
		t.Errorf("from-the-coding-agent backblaze lacks structured action line:\n%s", b2Out)
	}

	code, cfOut, cfErr := h.fromTheCodingAgent(h.addLinkToken()+"\n", "cloudflare")
	if code != 0 {
		t.Fatalf("from-the-coding-agent cloudflare: exit %d\n%s%s", code, cfOut, cfErr)
	}
	for _, humanOnly := range []string{"Cloudflare setup", "Link token (one-time)", "Your coding agent carries on", "Links\n"} {
		if strings.Contains(cfOut, humanOnly) {
			t.Errorf("from-the-coding-agent cloudflare included human preamble %q:\n%s", humanOnly, cfOut)
		}
	}
	if !strings.Contains(cfOut, "✓ Signed in to Cloudflare account") || !strings.Contains(cfOut, "✓ Deleted the link token") {
		t.Errorf("from-the-coding-agent cloudflare lacks structured action lines:\n%s", cfOut)
	}
}
