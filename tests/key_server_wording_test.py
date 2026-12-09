#!/usr/bin/env python3
"""No "systems desk" or bare "desk" in the text a person reads.

  python3 tests/key_server_wording_test.py

The credential and jump host is called a "key server" everywhere a person
reads. Older names ("systems desk" and bare "desk") must not appear in
user-facing docs, templates, Go messages, or key server scripts.

Scanned: README.md; the template's README.md; the `text` code blocks and
quoted (>) lines of initial_setup/*.md, operating_guides/*.md and
talking_with_the_team.md; the string literals of set_up_outside_services/*.go
(not *_test.go); and the messages that the key server's own commands print
(roles/key_server/files: the lines that echo, printf or print).
"""
import ast
import io
import re
import tokenize
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
T = ROOT / 'skills/monkeymaxxing-stack/systems_repository_template'

# "systems desk", "systems desks", or bare "desk"/"desks" as a word (not
# "desktop").
OLD_DESK_WORDING = re.compile(r'\b(?:systems\s+)?desks?\b', re.IGNORECASE)

# Files left out of the scan, each with its reason.
EXCEPTIONS = {
    'set_up_outside_services/passphrase_words.go':
        'its raw string is the list of dictionary words for recovery passphrases, and "desk" is one of the words',
}


def old_desk_columns(line):
    for m in OLD_DESK_WORDING.finditer(line):
        yield m.start()


def text_blocks(path):
    """(line_number, line) for every line inside a ```text block, and every
    quoted line (starting with ">") outside code blocks: the "Tell the
    person" messages and chapter 0's map are quotes."""
    inside = False
    in_code = False
    for number, line in enumerate(path.read_text().splitlines(), 1):
        stripped = line.strip()
        if stripped.startswith('```'):
            in_code = not in_code
            inside = in_code and stripped[3:].strip() == 'text'
            continue
        if inside or (not in_code and stripped.startswith('>')):
            yield number, line


def whole_file(path):
    for number, line in enumerate(path.read_text().splitlines(), 1):
        yield number, line


def go_strings(path):
    text = path.read_text()
    out = []
    for m in re.finditer(r'"(?:[^"\\\n]|\\.)*"|`[^`]*`|//[^\n]*', text):
        if m.group().startswith('//'):
            continue
        line_number = text.count('\n', 0, m.start()) + 1
        for offset, part in enumerate(m.group().split('\n')):
            out.append((line_number + offset, part))
    return out


PRINTING = re.compile(r'\b(echo|printf|die|fail|warn|say)\b|>&2')


def python_strings(text):
    """(row, column, token text) of every string in a Python file except docstrings."""
    docstring_rows = set()
    for node in ast.walk(ast.parse(text)):
        if isinstance(node, (ast.Module, ast.FunctionDef, ast.ClassDef)):
            if ast.get_docstring(node, clean=False) is not None:
                docstring_rows.add(node.body[0].value.lineno)
    for token in tokenize.generate_tokens(io.StringIO(text).readline):
        if token.type == tokenize.STRING and token.start[0] not in docstring_rows:
            yield token.start[0], token.start[1], token.string


def printed_lines(path):
    """The text a key server command prints to the person. Python commands:
    every string in the file except docstrings. Shell commands: the echo and
    printf lines. Comments and docstrings are for developers and are not scanned."""
    text = path.read_text()
    if text.startswith('#!') and 'python' in text.splitlines()[0]:
        for row, _, string in python_strings(text):
            for offset, part in enumerate(string.split('\n')):
                yield row + offset, part
        return
    for number, line in enumerate(text.splitlines(), 1):
        stripped = line.strip()
        if stripped and not stripped.startswith('#') and PRINTING.search(stripped):
            yield number, line


class KeyServerWordingTest(unittest.TestCase):
    def sources(self):
        yield ROOT / 'README.md', whole_file
        yield T / 'README.md', whole_file
        yield T / 'talking_with_the_team.md', text_blocks
        for folder in ('initial_setup', 'operating_guides'):
            for path in sorted((T / folder).glob('*.md')):
                yield path, text_blocks
        for path in sorted((ROOT / 'set_up_outside_services').glob('*.go')):
            if not path.name.endswith('_test.go') and str(path.relative_to(ROOT)) not in EXCEPTIONS:
                yield path, go_strings
        for path in sorted((T / 'roles/key_server/files').iterdir()):
            if path.is_file() and path.suffix in ('', '.sh'):
                yield path, printed_lines

    def test_no_old_desk_wording_in_text_a_person_reads(self):
        problems = []
        for path, lines_of in self.sources():
            for number, line in lines_of(path):
                for _ in old_desk_columns(line):
                    problems.append('%s:%d: %s' % (
                        path.relative_to(ROOT), number, line.strip()[:140]))
                    break
        self.assertEqual(problems, [], 'write "key server", not "systems desk" or "desk":\n' + '\n'.join(problems))

    def test_the_pattern_itself(self):
        bad = ['Your desk is locked.', 'your systems desk', 'the Systems Desk', 'every other desks']
        good = ['your key server', 'your desktop computer', '`ssh key01-lock`', 'key01-agent',
                'roles/key_server/files', 'key-server-ssh-agent.service', 'host key01']
        for line in bad:
            self.assertTrue(list(old_desk_columns(line)), line)
        for line in good:
            self.assertFalse(list(old_desk_columns(line)), line)


if __name__ == '__main__':
    unittest.main()
