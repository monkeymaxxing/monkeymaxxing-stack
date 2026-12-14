package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// terminalStyle formats headings, status markers, and emphasis for an output
// stream. When color is true (an interactive TTY without NO_COLOR and with
// TERM != "dumb"), it wraps markers and headings in subtle ANSI codes; when
// color is false, it emits clean plain text with the same structural markers.
type terminalStyle struct {
	color bool
}

const (
	ansiReset      = "\033[0m"
	ansiBold       = "\033[1m"
	ansiDim        = "\033[2m"
	ansiGreen      = "\033[32m"
	ansiBoldGreen  = "\033[1;32m"
	ansiBoldYellow = "\033[1;33m"
)

func fdIsTerminal(fd uintptr) bool {
	_, err := getTermios(fd)
	return err == nil
}

func writerIsTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	return fdIsTerminal(file.Fd())
}

// shouldUseColor decides whether ANSI styling should be enabled given TTY
// status and the NO_COLOR and TERM environment variables.
func shouldUseColor(isTTY bool, noColor, term string) bool {
	if !isTTY {
		return false
	}
	if noColor != "" {
		return false
	}
	if term == "dumb" {
		return false
	}
	return true
}

func styleFor(w io.Writer) terminalStyle {
	return terminalStyle{
		color: shouldUseColor(writerIsTerminal(w), os.Getenv("NO_COLOR"), os.Getenv("TERM")),
	}
}

func (s terminalStyle) bold(text string) string {
	if !s.color || text == "" {
		return text
	}
	return ansiBold + text + ansiReset
}

func (s terminalStyle) heading(text string) string {
	return s.bold(text)
}

func (s terminalStyle) dim(text string) string {
	if !s.color || text == "" {
		return text
	}
	return ansiDim + text + ansiReset
}

func (s terminalStyle) ok(text string) string {
	if !s.color {
		return "✓ " + text
	}
	return ansiGreen + "✓" + ansiReset + " " + text
}

func (s terminalStyle) changed(text string) string {
	if !s.color {
		return "✓ " + text
	}
	return ansiBoldGreen + "✓" + ansiReset + " " + text
}

func (s terminalStyle) unchanged(text string) string {
	return s.dim("· " + text)
}

func (s terminalStyle) warn(text string) string {
	if !s.color {
		return "! " + text
	}
	return ansiBoldYellow + "!" + ansiReset + " " + text
}

func (e *environment) style() terminalStyle {
	return styleFor(e.out)
}

func (e *environment) section(format string, values ...any) {
	e.say("")
	e.say("%s", e.style().heading(fmt.Sprintf(format, values...)))
}

func (e *environment) sayOK(indent, format string, values ...any) {
	e.say("%s%s", indent, e.style().ok(fmt.Sprintf(format, values...)))
}

func (e *environment) sayChanged(indent, format string, values ...any) {
	e.say("%s%s", indent, e.style().changed(fmt.Sprintf(format, values...)))
}

func (e *environment) sayUnchanged(indent, format string, values ...any) {
	e.say("%s%s", indent, e.style().unchanged(fmt.Sprintf(format, values...)))
}

func (e *environment) sayWarn(indent, format string, values ...any) {
	e.say("%s%s", indent, e.style().warn(fmt.Sprintf(format, values...)))
}

func (e *environment) sayDim(indent, format string, values ...any) {
	e.say("%s%s", indent, e.style().dim(fmt.Sprintf(format, values...)))
}

// sayUnchangedItems prints a single dim summary line for unchanged items in a
// section, keeping reruns and rotations focused on what changed.
func (e *environment) sayUnchangedItems(indent string, items []string) {
	if len(items) == 0 {
		return
	}
	if len(items) == 1 {
		e.sayUnchanged(indent, "Unchanged: %s", items[0])
		return
	}
	e.sayUnchanged(indent, "Unchanged (%d): %s", len(items), strings.Join(items, ", "))
}
