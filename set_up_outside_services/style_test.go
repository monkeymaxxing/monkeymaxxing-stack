package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestShouldUseColorHonorsTTYNoColorAndDumbTerm(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		isTTY   bool
		noColor string
		term    string
		want    bool
	}{
		{"interactive xterm", true, "", "xterm-256color", true},
		{"interactive empty term", true, "", "", true},
		{"piped stdout", false, "", "xterm-256color", false},
		{"NO_COLOR set", true, "1", "xterm-256color", false},
		{"TERM dumb", true, "", "dumb", false},
		{"NO_COLOR and dumb", true, "true", "dumb", false},
	}
	for _, c := range cases {
		if got := shouldUseColor(c.isTTY, c.noColor, c.term); got != c.want {
			t.Errorf("%s: shouldUseColor(%v, %q, %q) = %v, want %v", c.name, c.isTTY, c.noColor, c.term, got, c.want)
		}
	}
}

func TestTerminalStylePlainAndANSIOutput(t *testing.T) {
	t.Parallel()
	plain := terminalStyle{color: false}
	if got := plain.heading("Tunnels"); got != "Tunnels" {
		t.Errorf("plain heading = %q", got)
	}
	if got := plain.bold("important"); got != "important" {
		t.Errorf("plain bold = %q", got)
	}
	if got := plain.dim("quiet"); got != "quiet" {
		t.Errorf("plain dim = %q", got)
	}
	if got := plain.ok("done"); got != "✓ done" {
		t.Errorf("plain ok = %q", got)
	}
	if got := plain.changed("created"); got != "✓ created" {
		t.Errorf("plain changed = %q", got)
	}
	if got := plain.unchanged("kept"); got != "· kept" {
		t.Errorf("plain unchanged = %q", got)
	}
	if got := plain.warn("act now"); got != "! act now" {
		t.Errorf("plain warn = %q", got)
	}
	for _, s := range []string{plain.heading("H"), plain.bold("B"), plain.dim("D"), plain.ok("O"), plain.changed("C"), plain.unchanged("U"), plain.warn("W")} {
		if strings.Contains(s, "\033[") {
			t.Errorf("plain style emitted ANSI escape: %q", s)
		}
	}

	styled := terminalStyle{color: true}
	for name, got := range map[string]string{
		"heading":   styled.heading("Tunnels"),
		"bold":      styled.bold("important"),
		"dim":       styled.dim("quiet"),
		"ok":        styled.ok("done"),
		"changed":   styled.changed("created"),
		"unchanged": styled.unchanged("kept"),
		"warn":      styled.warn("act now"),
	} {
		if !strings.Contains(got, "\033[") || !strings.Contains(got, ansiReset) {
			t.Errorf("TTY style %s lacks ANSI escapes: %q", name, got)
		}
	}
}

func TestStyleForNonFileWriterIsPlain(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	var buf bytes.Buffer
	if styleFor(&buf).color {
		t.Fatal("a bytes.Buffer is not a TTY and must not enable ANSI colors")
	}
}

func TestStyleHelperProcess(t *testing.T) {
	if os.Getenv("STYLE_HELPER") != "1" {
		t.Skip("runs only inside TestStyleForRealTTYAndNoColor")
	}
	st := styleFor(os.Stdout)
	os.Stdout.WriteString(st.heading("Heading") + "\n")
	os.Stdout.WriteString(st.changed("Created") + "\n")
}

const stylePTYDriver = `
import os, pty, sys, select, time
pid, fd = pty.fork()
if pid == 0:
    os.execv(sys.argv[1], [sys.argv[1], '-test.run=TestStyleHelperProcess', '-test.v'])
data = b''
end = time.time() + 10
while time.time() < end:
    if select.select([fd], [], [], 0.2)[0]:
        try:
            chunk = os.read(fd, 4096)
        except OSError:
            break
        if not chunk:
            break
        data += chunk
    else:
        _, status = os.waitpid(pid, os.WNOHANG)
        if status:
            break
sys.stdout.buffer.write(data)
`

func TestStyleForRealTTYAndNoColor(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runInPTY := func(noColor, term string) string {
		t.Helper()
		cmd := exec.Command("python3", "-c", stylePTYDriver, binary)
		cmd.Env = append(os.Environ(), "STYLE_HELPER=1", "NO_COLOR="+noColor, "TERM="+term)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("pty driver: %v\n%s", err, out)
		}
		return string(out)
	}

	ttyOut := runInPTY("", "xterm-256color")
	if !strings.Contains(ttyOut, ansiBold+"Heading"+ansiReset) || !strings.Contains(ttyOut, ansiBoldGreen+"✓"+ansiReset+" Created") {
		t.Errorf("real TTY without NO_COLOR should emit ANSI escapes:\n%q", ttyOut)
	}

	noColorOut := runInPTY("1", "xterm-256color")
	if strings.Contains(noColorOut, "\033[") {
		t.Errorf("NO_COLOR=1 on a real TTY must suppress ANSI escapes:\n%q", noColorOut)
	}
	if !strings.Contains(noColorOut, "Heading") || !strings.Contains(noColorOut, "✓ Created") {
		t.Errorf("NO_COLOR=1 output lost plain markers:\n%q", noColorOut)
	}

	dumbOut := runInPTY("", "dumb")
	if strings.Contains(dumbOut, "\033[") {
		t.Errorf("TERM=dumb on a real TTY must suppress ANSI escapes:\n%q", dumbOut)
	}
}
