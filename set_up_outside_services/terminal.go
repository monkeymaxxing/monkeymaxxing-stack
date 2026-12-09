package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// The hidden prompt turns the terminal's echo off with the standard
// library's ioctl, so the command needs no dependency for it. The terminal
// constants differ by system: terminal_linux.go and terminal_darwin.go.

var (
	terminalMutex sync.Mutex
	savedTerminal *syscall.Termios
	stdinReader   = bufio.NewReader(os.Stdin)
	// promptLineOpen says a question's label is on the screen and its answer
	// was not read, so the cursor is not at the start of a line. The next
	// question then starts on a new line: never two questions on one line.
	promptLineOpen bool
)

// ignoredTypedAhead is shown when keys pressed before a question appeared
// were thrown away, so a stray Enter or a paste meant for something else
// cannot answer it.
const ignoredTypedAhead = "Ignored what was typed before this question.  The setup waits for your answer below."

// beginQuestion makes the next question stand alone: it ends a line still
// open from an earlier question, throws away keys typed before this one
// (the terminal's unread input and what the reader holds) and says so, then
// the caller shows its label. Reason: a value pasted for an earlier step, or
// a second Enter, would otherwise answer a hidden or yes/no question the
// person had not read yet.
func beginQuestion(fd uintptr) {
	if promptLineOpen {
		fmt.Fprintln(os.Stdout)
	}
	dropped := stdinReader.Buffered()
	_, _ = stdinReader.Discard(dropped)
	dropped += unreadTerminalBytes(fd)
	flushUnreadTerminalInput(fd)
	if dropped > 0 {
		fmt.Fprintln(os.Stdout, ignoredTypedAhead)
	}
}

var errNoTerminal = errors.New("this command asks for keys at hidden prompts, so it needs your own terminal. Run it in your key server terminal, not through a pipe or your coding agent")

// errEmptyValue is Enter at a hidden prompt with nothing typed, which
// lock-the-key-server answers by asking again.
var errEmptyValue = errors.New("the value was empty")

func getTermios(fd uintptr) (*syscall.Termios, error) {
	var state syscall.Termios
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlGetTermios, uintptr(unsafe.Pointer(&state))); errno != 0 {
		return nil, errno
	}
	return &state, nil
}

func setTermios(fd uintptr, state *syscall.Termios) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, ioctlSetTermios, uintptr(unsafe.Pointer(state))); errno != 0 {
		return errno
	}
	return nil
}

func stdinIsTerminal() bool {
	_, err := getTermios(os.Stdin.Fd())
	return err == nil
}

// readHiddenLine prints label and reads one line with echo off.
func readHiddenLine(label string) (string, error) {
	fd := os.Stdin.Fd()
	state, err := getTermios(fd)
	if err != nil {
		return "", errNoTerminal
	}
	hidden := *state
	hidden.Lflag &^= syscall.ECHO
	hidden.Lflag |= syscall.ICANON | syscall.ISIG
	terminalMutex.Lock()
	savedTerminal = state
	terminalMutex.Unlock()
	// Echo goes off before the label shows, so a value pasted as soon as the
	// label appears never shows on the screen.
	if err := setTermios(fd, &hidden); err != nil {
		terminalMutex.Lock()
		savedTerminal = nil
		terminalMutex.Unlock()
		return "", err
	}
	beginQuestion(fd)
	fmt.Fprint(os.Stdout, label)
	promptLineOpen = true
	line, readErr := stdinReader.ReadString('\n')
	restoreTerminal()
	fmt.Fprintln(os.Stdout)
	promptLineOpen = false
	if readErr != nil {
		return "", errors.New("no value was entered")
	}
	value := strings.TrimRight(line, "\r\n")
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errEmptyValue
	}
	return value, nil
}

// readJSONLines reads lines from nextLine until they form one valid JSON
// value. A blank first line returns errEmptyValue.
func readJSONLines(nextLine func() (string, error)) (string, error) {
	var text strings.Builder
	// A key file is about a dozen lines; 200 leave room for any layout.
	for lines := 0; lines < 200; lines++ {
		line, err := nextLine()
		if err != nil {
			if lines == 0 && errors.Is(err, errEmptyValue) {
				return "", errEmptyValue
			}
			return "", err
		}
		if lines == 0 && strings.TrimSpace(line) == "" {
			return "", errEmptyValue
		}
		text.WriteString(line)
		if !strings.HasSuffix(line, "\n") {
			text.WriteByte('\n')
		}
		if json.Valid([]byte(text.String())) {
			return text.String(), nil
		}
	}
	return "", errors.New("the pasted text never closed its JSON. Paste the whole key file, from { to }")
}

// readHiddenJSON prints label once and reads one JSON value across as many
// lines as needed with echo kept off from before the label until the closing
// delimiter is read, so a multi-line paste is never truncated or echoed.
func readHiddenJSON(label string) (string, error) {
	fd := os.Stdin.Fd()
	state, err := getTermios(fd)
	if err != nil {
		return "", errNoTerminal
	}
	hidden := *state
	hidden.Lflag &^= syscall.ECHO
	hidden.Lflag |= syscall.ICANON | syscall.ISIG
	terminalMutex.Lock()
	savedTerminal = state
	terminalMutex.Unlock()
	if err := setTermios(fd, &hidden); err != nil {
		terminalMutex.Lock()
		savedTerminal = nil
		terminalMutex.Unlock()
		return "", err
	}
	defer func() {
		// Drain any trailing whitespace/newlines pasted after the closing
		// delimiter while echo is still off, then restore the terminal.
		_, _ = stdinReader.Discard(stdinReader.Buffered())
		flushUnreadTerminalInput(fd)
		restoreTerminal()
		fmt.Fprintln(os.Stdout)
		promptLineOpen = false
	}()
	beginQuestion(fd)
	fmt.Fprint(os.Stdout, label)
	promptLineOpen = true
	return readJSONLines(func() (string, error) {
		line, readErr := stdinReader.ReadString('\n')
		if readErr != nil && len(line) == 0 {
			return "", errors.New("no value was entered")
		}
		return line, nil
	})
}

// readVisibleLine prints label and reads one line, shown as typed.
func readVisibleLine(label string) (string, error) {
	if !stdinIsTerminal() {
		return "", errNoTerminal
	}
	beginQuestion(os.Stdin.Fd())
	fmt.Fprint(os.Stdout, label)
	promptLineOpen = true
	line, err := stdinReader.ReadString('\n')
	if err != nil {
		return "", errors.New("no answer was entered")
	}
	promptLineOpen = false
	return strings.TrimSpace(line), nil
}

// restoreTerminal turns echo back on after an interrupted hidden prompt.
func restoreTerminal() {
	terminalMutex.Lock()
	defer terminalMutex.Unlock()
	if savedTerminal != nil {
		_ = setTermios(os.Stdin.Fd(), savedTerminal)
		savedTerminal = nil
	}
}

// clearTerminal clears the screen and its scrollback, so a secret shown on
// the screen does not stay there.
func clearTerminal() {
	fmt.Fprint(os.Stdout, "\033[3J\033[H\033[2J")
}
