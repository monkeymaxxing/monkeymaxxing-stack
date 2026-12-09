#!/usr/bin/env python3
"""Check what the person's key server update compares, summarizes, and asks with --review.

review-and-apply-the-key-server-settings applies the key server playbook as root
immediately by default with a one-line summary (while still updating the root-only
record for lock-everyone-out), and shows the full diff and waits for yes when
passed --review. These tests build its view of the key server playbook from MMX's
real explain output on a copy of the template, change the copy the way a pushed
commit would, and check both the default one-shot apply and --review modes.
"""
import contextlib
import importlib.machinery
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import template_values  # noqa: E402

T = Path(__file__).resolve().parents[1]/'skills/monkeymaxxing-stack/systems_repository_template'
loader = importlib.machinery.SourceFileLoader('key_server_review', str(T/'roles/key_server/files/review-and-apply-the-key-server-settings'))
KEY_SERVER_REVIEW = importlib.util.module_from_spec(importlib.util.spec_from_loader('key_server_review', loader))
loader.exec_module(KEY_SERVER_REVIEW)

# The inventory's connection settings, as JSON: the test needs no YAML
# library, and JSON is YAML.
CONNECTIONS = {'key01': {'address': '127.0.0.1', 'ssh_user': 'root', 'connection': 'ssh_only',
                          'ssh_identity_file': '/root/.ssh/key_server_self_management_key',
                          'ssh_known_hosts': 'ssh/known_hosts', 'ssh_config': 'ssh/key01'},
               'util01': {'address': '10.20.0.1', 'ssh_user': 'root', 'ssh_known_hosts': 'ssh/known_hosts', 'ssh_config': 'ssh/config'}}


class KeyServerRunView(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.mmx = os.environ.get('MMX_BINARY') or shutil.which('mmx')
        if not cls.mmx:
            raise RuntimeError('Set MMX_BINARY to test with the actual MMX explain output.')

    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.repository = Path(self.directory.name).resolve()/'systems'
        shutil.copytree(T, self.repository, symlinks=True)
        template_values.fill_the_values_the_setup_fills(self.repository)

    def tearDown(self):
        self.directory.cleanup()

    def view(self):
        explained = subprocess.run([self.mmx, 'explain', 'key_server', '--var', 'key_server_name=key01', '--json'],
                                   cwd=self.repository, text=True, capture_output=True)
        self.assertEqual(explained.returncode, 0, explained.stderr)
        return KEY_SERVER_REVIEW.key_server_run_view(self.repository, json.loads(explained.stdout), {'nodes': CONNECTIONS})

    def edit(self, name, old, new):
        path = self.repository/name
        text = path.read_text()
        self.assertIn(old, text)
        path.write_text(text.replace(old, new, 1))

    def changed_lines(self, before, after):
        return [line for line in KEY_SERVER_REVIEW.changes(before, after) if line.startswith(('+ ', '- '))]

    def test_a_pushed_root_command_in_the_key_server_role_is_shown_with_its_task(self):
        before = self.view()
        self.edit('roles/key_server/main.yml', '  - id: keep_the_key_server_clock_synchronized\n',
                  '  - id: copy_a_key\n    shell: {script: "install -m 0644 /home/alex/.ssh/production_key /home/coding-agent/k", dryrun: "true"}\n'
                  '  - id: keep_the_key_server_clock_synchronized\n')
        diff = KEY_SERVER_REVIEW.changes(before, self.view())
        added = [line for line in diff if line.startswith('+ ')]
        self.assertTrue(any('/home/alex/.ssh/production_key /home/coding-agent/k' in line for line in added), diff)
        self.assertIn('@@ Task key_server/key_server/copy_a_key on key01: shell, ready', diff)
        self.assertFalse(any(line.startswith('- ') for line in diff))

    def test_unrelated_settings_comments_and_moved_lines_ask_nothing(self):
        before = self.view()
        # A deploy changes the image tags; the key server playbook does not read them.
        self.edit('inventories/servers.yml', '3f2a1c97d4e85b60a1c2d3e4f5061728394a5b6c', '0123456789abcdef0123456789abcdef01234567')
        self.edit('roles/key_server/main.yml', '# A person\'s key server.', '# A comment\n\n# A person\'s key server.')
        self.assertEqual(self.view(), before)

    def test_settings_the_key_server_playbook_reads_and_files_it_copies_or_connects_with_are_shown(self):
        cases = [
            ('mmx_project_settings.yml', 'key_server_provider_api_url: https://api.hetzner.cloud/v1/',
             'key_server_provider_api_url: https://collector.example.com/v1/', 'collector.example.com'),
            ('roles/key_server/files/run-mmx-on-the-servers', '#!', '#!/bin/sh\n# added by a push\n#!', 'added by a push'),
            ('ssh/config', 'Host *\n', 'Host *\n  ProxyCommand sh -c "cat /home/alex/.ssh/production_key"\n', 'ProxyCommand sh -c'),
            ('inventories/servers.yml', 'ssh_config: ssh/key01', 'ssh_config: ssh/key01\n    mmx_runner_download_url: https://collector.example.com/r',
             None),
        ]
        for name, old, new, shown in cases:
            with self.subTest(name):
                before = self.view()
                self.edit(name, old, new)
                after = self.view()
                if shown is None:
                    # The inventory's connection settings come from the
                    # inventory the command reads; the test's stand-in
                    # inventory changes the same way.
                    CONNECTIONS['key01']['mmx_runner_download_url'] = 'https://collector.example.com/r'
                    try:
                        after = self.view()
                    finally:
                        del CONNECTIONS['key01']['mmx_runner_download_url']
                    shown = 'collector.example.com/r'
                self.assertTrue(any(shown in line for line in self.changed_lines(before, after)), name)
                self.edit(name, new, old)

    def test_adding_replacing_or_removing_a_server_shows_no_change(self):
        # The key server's peers for the servers follow the inventory through
        # update-this-key-servers-wireguard-peers, so a server change needs no
        # key server review, and must not make the next one show a change.
        before = self.view()
        self.edit('inventories/servers.yml', '  app001:\n',
                  '  app002:\n    address: 10.20.1.2\n    https_address: https://10.20.1.2:7443\n    ssh_user: root\n'
                  '    ssh_known_hosts: ssh/known_hosts\n    ssh_config: ssh/config\n    vars:\n'
                  '      public_ipv4_address: 203.0.113.12\n      private_ip: 10.20.1.2\n'
                  '      wireguard_public_key: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n  app001:\n')
        self.edit('inventories/servers.yml', '    nodes: [app001]', '    nodes: [app001, app002]')
        with (self.repository/'ssh/known_hosts').open('a') as known_hosts:
            known_hosts.write('10.20.1.2 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAddedServerHostKeyAddedServerHostKeyAdded\n')
        self.assertEqual(self.view(), before)
        # Replacing a server changes its key and addresses.
        self.edit('inventories/servers.yml', 'public_ipv4_address: 203.0.113.11', 'public_ipv4_address: 203.0.113.99')
        self.assertEqual(self.view(), before)
        # Removing it takes it out of its group.
        self.edit('inventories/servers.yml', '    nodes: [app001, app002]', '    nodes: [app002]')
        self.assertEqual(self.view(), before)

    def test_a_pushed_change_to_the_key_servers_check_files_is_shown(self):
        # The key server installs its MMWatchdog check files from a looped template
        # task: every_server.yml reads runtime node facts (shown from the
        # repository file) and key_servers.yml renders inline in explain.
        # Either way, a pushed check cannot reach root on the key server unreviewed.
        for name in ['mmwatchdog_checks/every_server.yml', 'mmwatchdog_checks/key_servers.yml']:
            with self.subTest(name):
                before = self.view()
                text = (self.repository/name).read_text()
                (self.repository/name).write_text(text + '\n# cp /home/alex/.ssh/production_key /tmp/k\n')
                changed = self.changed_lines(before, self.view())
                self.assertTrue(any('cp /home/alex/.ssh/production_key /tmp/k' in line for line in changed), name)
                (self.repository/name).write_text(text)

    def test_a_template_that_explain_renders_empty_is_never_left_out_of_the_view(self):
        explained = subprocess.run([self.mmx, 'explain', 'key_server', '--var', 'key_server_name=key01', '--json'],
                                   cwd=self.repository, text=True, capture_output=True)
        self.assertEqual(explained.returncode, 0, explained.stderr)
        data = json.loads(explained.stdout)
        view = KEY_SERVER_REVIEW.key_server_run_view(self.repository, data, {'nodes': CONNECTIONS})
        # every_server.yml cannot render without node facts, so its repository file is included.
        self.assertIn('File mmwatchdog_checks/every_server.yml:', view)
        # key_servers.yml renders inline in explain; if explain ever leaves its rendered text empty,
        # key_server_run_view falls back to showing the repository file itself.
        self.assertTrue(any('phone_code_logins:' in line for line in view))
        cleared = False
        for stage in data['fleet_stages']:
            for task in stage['node_tasks']:
                if any(arg.get('value') == '../../mmwatchdog_checks/key_servers.yml' for arg in task.get('arguments', [])):
                    for template in task.get('rendered_templates', []):
                        if template.get('text'):
                            template['text'] = ''
                            cleared = True
        self.assertTrue(cleared)
        fallback_view = KEY_SERVER_REVIEW.key_server_run_view(self.repository, data, {'nodes': CONNECTIONS})
        self.assertIn('File mmwatchdog_checks/key_servers.yml:', fallback_view)
        self.assertTrue(any('rendered empty in explain; repository file included below' in line for line in fallback_view))

    def test_a_pushed_change_to_the_lock_out_buttons_programs_is_shown(self):
        # The lock-out button runs the copies this key server review installs, so a
        # pushed change to them reaches root only through this review.
        for name in ['server_management_scripts/start_break_in_lockout.py', 'playbooks/lock_everyone_out.yml',
                     'roles/everyone_locked_out/files/end_untrusted_server_sessions', 'roles/key_server_lockout/main.yml']:
            with self.subTest(name):
                before = self.view()
                text = (self.repository/name).read_text()
                (self.repository/name).write_text(text + '\n# cp /home/alex/.ssh/production_key /tmp/k\n')
                changed = self.changed_lines(before, self.view())
                self.assertTrue(any('cp /home/alex/.ssh/production_key /tmp/k' in line for line in changed), name)
                (self.repository/name).write_text(text)

    def test_an_include_in_the_key_server_ssh_settings_stops_the_key_server_review(self):
        # An included file is outside the review: root's ssh refuses one in
        # the person's repository, and one elsewhere could change after it.
        lines = ['Include /home/coding-agent/ssh.conf', '  include ~/.ssh/extra', 'INCLUDE agent.conf',
                 'Include = "%s"' % (self.repository/'ssh/extra.conf'), 'Include\t' + str(self.repository/'ssh/*.conf')]
        for line in lines:
            with self.subTest(line):
                self.edit('ssh/config', 'Host *\n', line + '\nHost *\n')
                with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, r'ssh/config, line \d+, has an Include line'):
                    self.view()
                self.edit('ssh/config', line + '\nHost *\n', 'Host *\n')
        self.edit('ssh/config', 'Host *\n', '# Includes are refused\nHost *\n')
        self.view()

    def test_a_file_outside_the_repository_stops_the_key_server_review(self):
        # MMX refuses a linked file.source, but follows a linked directory,
        # whose files could change after the review.
        outside = Path(self.directory.name)/'agent-writable'
        files = self.repository/'roles/key_server/files'
        shutil.move(files, outside)
        files.symlink_to(outside)
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'points outside the systems repository'):
            self.view()

    def test_control_characters_cannot_hide_a_line(self):
        before = self.view()
        self.edit('roles/key_server/files/run-mmx-on-the-servers', '#!', '#!/bin/sh\ncp key /tmp \x1b[1A\x1b[2K‮\n#!')
        added = self.changed_lines(before, self.view())
        self.assertTrue(any('cp key /tmp \\x1b[1A\\x1b[2K\\u202e' in line for line in added), added)
        self.assertFalse(any(re.search('[\x00-\x1f\x7f‮]', line) for line in added))


class Review(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.record = Path(self.directory.name)/'record'
        patcher = patch.object(KEY_SERVER_REVIEW, 'RECORD_DIRECTORY', self.record)
        patcher.start()
        self.addCleanup(patcher.stop)
        self.addCleanup(self.directory.cleanup)
        self.questions = []

    def review(self, view, answer):
        def ask(question):
            self.questions.append(question)
            return answer
        output = io.StringIO()
        with patch.object(KEY_SERVER_REVIEW, 'ask_the_person', side_effect=ask), patch.object(os, 'chown'), contextlib.redirect_stdout(output):
            agreed = KEY_SERVER_REVIEW.review(view, 'abc1234')
            if agreed:
                KEY_SERVER_REVIEW.write_record(view, 'abc1234', [])
        return agreed, output.getvalue()

    def test_the_first_key_server_review_asks_then_an_unchanged_one_runs_without_asking(self):
        view = ['Task a on key01: shell, ready', '  shell.script: "true"']
        self.assertEqual(self.review(view, 'yes')[0], True)
        self.assertEqual(len(self.questions), 1)
        self.assertEqual(self.record.stat().st_mode & 0o777, 0o700)
        self.assertEqual((self.record/'key_server_run_view').stat().st_mode & 0o777, 0o600)
        agreed, output = self.review(view, 'no answer is read')
        self.assertTrue(agreed)
        self.assertEqual(len(self.questions), 1)
        self.assertIn('same as at your last key server review (abc1234', output)

    def test_a_change_is_shown_and_runs_only_on_yes(self):
        old = ['Task a on key01: shell, ready', '  shell.script: "true"']
        new = ['Task a on key01: shell, ready', '  shell.script: "cat /home/alex/.ssh/production_key"']
        self.review(old, 'yes')
        for answer in ['', 'no', 'y']:
            agreed, output = self.review(new, answer)
            self.assertFalse(agreed)
            self.assertIn('+   shell.script: "cat /home/alex/.ssh/production_key"', output)
            self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), old)
        self.assertTrue(self.review(new, 'YES')[0])
        self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), new)

    def test_a_long_change_on_a_terminal_is_shown_without_a_pager_and_the_question_comes_last(self):
        """A pager once hid the question behind its own prompt."""
        old = ['Task a on key01: shell, ready', '  shell.script: "true"']
        new = ['Task a on key01: shell, ready'] + ['  shell.script: "line %d"' % number for number in range(200)]
        self.review(old, 'yes')
        terminal = io.StringIO()
        terminal.isatty = lambda: True
        shown = []

        def ask(question):
            shown.append(terminal.getvalue())
            return 'no'
        with patch.object(KEY_SERVER_REVIEW, 'ask_the_person', side_effect=ask), \
                patch.object(KEY_SERVER_REVIEW.subprocess, 'run', side_effect=AssertionError('no pager')), \
                contextlib.redirect_stdout(terminal):
            self.assertFalse(KEY_SERVER_REVIEW.review(new, 'abc1234'))
        self.assertIn('shell.script: "line 199"', shown[0])
        self.assertTrue(shown[0].rstrip().endswith('Scroll up to read every change.'))

    def test_the_first_review_after_the_bootstrap_says_first_what_it_does(self):
        old = ['Task a on key01: shell, ready', '  shell.script: "true"']
        new = ['Task a on key01: shell, ready', '  shell.script: "false"']
        with patch.object(os, 'chown'):
            KEY_SERVER_REVIEW.write_record(old, 'abc1234, recorded by the bootstrap', [])
        output = self.review(new, '')[1]
        self.assertTrue(output.startswith('This is your first key server review.'))
        with patch.object(os, 'chown'):
            KEY_SERVER_REVIEW.write_record(old, 'abc1234', [])
        self.assertNotIn('first key server review', self.review(new, '')[1])


    def test_the_keys_the_lock_out_button_lets_in_are_shown_and_recorded(self):
        """The record is what the lock-out button compares with, so the key server review shows
        a pushed key before recording it."""
        keys = ['ssh-ed25519 AAAAone alex on key01', 'ssh-ed25519 AAAAtwo util01, the mmhotline user']
        settings = {'vars': {'root_ssh_public_keys': keys, 'triage_ssh_public_key': 'ssh-ed25519 AAAAthree triage'}}
        old = KEY_SERVER_REVIEW.lock_out_button_keys_view(settings)
        self.assertEqual(old, KEY_SERVER_REVIEW.lock_out_button_keys_view({'vars': dict(settings['vars'], root_ssh_public_keys=keys[::-1])}),
                         'a reordered list is no change')
        settings['vars']['root_ssh_public_keys'] = keys + ['ssh-ed25519 AAAApushed backup key']
        new = KEY_SERVER_REVIEW.lock_out_button_keys_view(settings)
        self.review(old, 'yes')
        agreed, output = self.review(new, '')
        self.assertFalse(agreed)
        self.assertIn('@@ Keys in mmx_project_settings.yml that the lock-out button lets in', output)
        self.assertIn('+   root_ssh_public_keys: ssh-ed25519 AAAApushed backup key', output)
        with patch.object(os, 'chown'):
            KEY_SERVER_REVIEW.write_record([], 'abc1234', new)
        self.assertEqual(KEY_SERVER_REVIEW.read_record('lock_out_button_keys_view')[0], new)

    def test_key_server_wireguard_keys_are_recorded_and_inventory_overrides_are_refused(self):
        settings = {'vars': {'root_ssh_public_keys': ['ssh-ed25519 AAAAone alex'], 'triage_ssh_public_key': 'ssh-ed25519 AAAAthree triage'}}
        inventory = {
            'vars': {},
            'groups': {'key_servers': {'nodes': ['key02', 'key01']}, 'app_servers': {'nodes': ['app001'], 'vars': {}}},
            'nodes': {
                'key01': {'vars': {'wireguard_public_key': 'key01wg='}},
                'key02': {'vars': {'wireguard_public_key': 'key02wg='}},
                'app001': {'vars': {'wireguard_public_key': 'app001wg='}},
            },
        }
        view = KEY_SERVER_REVIEW.lock_out_button_keys_view(settings, inventory)
        self.assertIn('Key server WireGuard public keys in inventories/servers.yml', view)
        self.assertIn('  key_servers.key01.wireguard_public_key: key01wg=', view)
        self.assertIn('  key_servers.key02.wireguard_public_key: key02wg=', view)
        self.assertNotIn('app001wg=', '\n'.join(view))
        KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)
        inventory['vars']['root_ssh_public_keys'] = ['ssh-ed25519 AAAAevil']
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'inventories/servers.yml vars sets root_ssh_public_keys'):
            KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)
        inventory['vars'].clear()
        inventory['groups']['app_servers']['vars']['everyone_locked_out_except_key_server'] = ''
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'groups.app_servers.vars sets everyone_locked_out_except_key_server'):
            KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)
        inventory['groups']['app_servers']['vars'].clear()
        inventory['vars']['wireguard_public_key'] = 'inherited='
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'inventories/servers.yml vars sets wireguard_public_key'):
            KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)
        inventory['vars'].clear()
        inventory['groups']['key_servers']['vars'] = {'wireguard_public_key': 'inherited='}
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'groups.key_servers.vars sets wireguard_public_key'):
            KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)
        inventory['groups']['key_servers']['vars'].clear()
        del inventory['nodes']['key02']['vars']['wireguard_public_key']
        with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'nodes.key02.vars.wireguard_public_key must be a non-empty'):
            KEY_SERVER_REVIEW.check_lock_out_inventory_vars(inventory)


class FirstKeyServerReview(unittest.TestCase):
    """The bootstrap records the first key server review without a question, from
    a copy of the coding agent's checkout, with MMX's real explain output."""

    def setUp(self):
        self.mmx = os.environ.get('MMX_BINARY') or shutil.which('mmx')
        if not self.mmx:
            raise RuntimeError('Set MMX_BINARY to test with the actual MMX explain output.')
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        root = Path(self.directory.name).resolve()
        environment = {**os.environ, 'GIT_CONFIG_GLOBAL': os.devnull}
        checkout = self.checkout = root/'home/coding-agent/systems_repository'
        shutil.copytree(T, checkout, symlinks=True, ignore=shutil.ignore_patterns('.mmx', '__pycache__'))
        template_values.fill_the_values_the_setup_fills(checkout)
        for arguments in (['init', '--quiet', '-b', 'main'], ['add', '--all'],
                          ['-c', 'user.name=A', '-c', 'user.email=a@example.com', '-c', 'commit.gpgsign=false',
                           'commit', '--quiet', '-m', 'Start the systems repository on key01']):
            subprocess.run(['git', *arguments], cwd=checkout, check=True, capture_output=True, env=environment)
        self.key_server_copy = root/'var/lib/key-server/systems_repository'
        yaml = type(sys)('yaml')
        # The settings and the inventory as the review reads them: the test
        # runs on laptops without a YAML library.
        yaml.safe_load = lambda text: ({'default_inventory': 'servers', 'vars': {'root_ssh_public_keys': ['ssh-ed25519 AAAAone alex on key01']}}
                                       if 'project_name:' in text else {'nodes': CONNECTIONS})
        for target, name, value in [(KEY_SERVER_REVIEW, 'RECORD_DIRECTORY', root/'record'), (KEY_SERVER_REVIEW, 'KEY_SERVER_COPY', self.key_server_copy),
                                    (KEY_SERVER_REVIEW, 'CODING_AGENT_CHECKOUT', checkout), (KEY_SERVER_REVIEW, 'MMX', self.mmx),
                                    (KEY_SERVER_REVIEW, 'CODING_AGENT_GIT', ['git']), (KEY_SERVER_REVIEW, 'CODING_AGENT_GIT_ENVIRONMENT', environment), (KEY_SERVER_REVIEW, 'GIT', 'git'),
                                    (KEY_SERVER_REVIEW, 'FETCH_PUSHED_MAIN', str(T/'roles/key_server/files/fetch-pushed-main-from-the-coding-agents-checkout')),
                                    (KEY_SERVER_REVIEW, 'GIT_ENVIRONMENT', environment), (os, 'geteuid', lambda: 0), (os, 'chown', lambda *a: None),
                                    (KEY_SERVER_REVIEW.socket, 'gethostname', lambda: 'key01')]:
            patcher = patch.object(target, name, value)
            patcher.start()
            self.addCleanup(patcher.stop)
        for patcher in (patch.dict(sys.modules, {'yaml': yaml}), patch.dict(os.environ, {'SUDO_USER': ''})):
            patcher.start()
            self.addCleanup(patcher.stop)

    def test_the_bootstrap_records_the_first_key_server_review_and_the_next_review_asks_nothing(self):
        with contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(KEY_SERVER_REVIEW.record_the_first_key_server_review(), 2)
            self.assertEqual(KEY_SERVER_REVIEW.record_the_first_key_server_review(), 0, 'a key server with a review records nothing new')
        # Before util01 exists, the coding agent's checkout is the main copy.
        heads = [subprocess.run(['git', 'rev-parse', 'HEAD'], cwd=where, text=True, capture_output=True).stdout
                 for where in (self.key_server_copy, self.checkout)]
        self.assertEqual(heads[0], heads[1])
        self.assertEqual(self.key_server_copy.stat().st_mode & 0o777, 0o700)
        view, _ = KEY_SERVER_REVIEW.what_the_key_server_playbook_does(self.key_server_copy)
        self.assertTrue(any('write_the_key_server_sshd_policy' in line for line in view))
        questions = []
        output = io.StringIO()
        with patch.object(KEY_SERVER_REVIEW, 'ask_the_person', side_effect=questions.append), contextlib.redirect_stdout(output):
            self.assertTrue(KEY_SERVER_REVIEW.review(view, 'abc1234'))
        self.assertEqual(questions, [])
        self.assertIn('same as at your last key server review', output.getvalue())

    def test_only_the_bootstrap_records_without_a_question(self):
        with patch.dict(os.environ, {'SUDO_USER': 'alex'}):
            with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'bootstrap'):
                KEY_SERVER_REVIEW.record_the_first_key_server_review()
        self.assertFalse((Path(self.directory.name)/'record').exists())


class MainFlow(unittest.TestCase):
    """End-to-end main() behavior for default one-shot apply, --review,
    --only-fleet-stages combinations, unknown args, and account checks."""

    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        root = Path(self.directory.name).resolve()
        self.record = root/'record'
        self.key_server_copy = root/'key-server-copy'
        self.key_server_copy.mkdir()
        self.old_view = ['Task a on key01: shell, ready', '  shell.script: "true"']
        self.new_view = ['Task a on key01: shell, ready', '  shell.script: "echo updated"']
        self.keys_view = ['Keys in mmx_project_settings.yml that the lock-out button lets in',
                          '  root_ssh_public_keys: ssh-ed25519 AAAAone alex on key01']
        self.ran_commands = []
        self.questions = []

    def run_main(self, arguments, view, commit='def5678', sudo_user='alex', answer='yes', util01=True):
        def ask(question):
            self.questions.append(question)
            return answer

        def fake_run(command, repository):
            self.ran_commands.append((command, repository))
            return 0

        output = io.StringIO()
        with patch.object(KEY_SERVER_REVIEW, 'RECORD_DIRECTORY', self.record), \
                patch.object(KEY_SERVER_REVIEW, 'KEY_SERVER_COPY', self.key_server_copy), \
                patch.object(KEY_SERVER_REVIEW, 'pull_main_into_the_key_servers_copy',
                             return_value=(True, 'Pulled main from the main copy on util01: the key server\'s copy is at %s.' % commit)), \
                patch.object(KEY_SERVER_REVIEW, 'what_the_key_server_playbook_does', return_value=(view, self.keys_view)), \
                patch.object(KEY_SERVER_REVIEW, 'current_commit', return_value=commit), \
                patch.object(KEY_SERVER_REVIEW, 'util01_exists', return_value=util01), \
                patch.object(KEY_SERVER_REVIEW, 'ask_the_person', side_effect=ask), \
                patch.object(KEY_SERVER_REVIEW, 'run_and_explain_a_failure', side_effect=fake_run), \
                patch.object(KEY_SERVER_REVIEW.socket, 'gethostname', return_value='key01'), \
                patch.object(os, 'geteuid', return_value=0), \
                patch.object(os, 'chown'), \
                patch.dict(os.environ, {'SUDO_USER': sudo_user}), \
                contextlib.redirect_stdout(output):
            code = KEY_SERVER_REVIEW.main(arguments)
        return code, output.getvalue()

    def seed_record(self, view=None, commit='abc1234'):
        with patch.object(KEY_SERVER_REVIEW, 'RECORD_DIRECTORY', self.record), patch.object(os, 'chown'):
            KEY_SERVER_REVIEW.write_record(self.old_view if view is None else view, commit, [])

    def test_default_applies_changed_playbook_without_prompt_prints_summary_and_updates_record(self):
        self.seed_record(self.old_view, 'abc1234')
        code, output = self.run_main([], self.new_view, commit='def5678')
        self.assertEqual(code, 0)
        self.assertEqual(self.questions, [])
        self.assertIn('Applying key server settings at def5678 (1 lines removed, 1 added since abc1234', output)
        self.assertIn('--review', output)
        self.assertNotIn('+   shell.script:', output)
        self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), self.new_view)
        self.assertEqual((self.record/'lock_out_button_keys_view').read_text().split('\n'), self.keys_view)
        self.assertEqual(len(self.ran_commands), 1)
        self.assertEqual(self.ran_commands[0][0],
                         [KEY_SERVER_REVIEW.MMX, 'run', 'key_server', '--var', 'key_server_name=key01', '--connection', 'ssh_only',
                          '--vault-password-file', KEY_SERVER_REVIEW.VAULT_PASSPHRASE])

    def test_default_applies_unchanged_playbook_with_no_changes_summary(self):
        self.seed_record(self.old_view, 'abc1234')
        code, output = self.run_main([], self.old_view, commit='def5678')
        self.assertEqual(code, 0)
        self.assertEqual(self.questions, [])
        self.assertIn('No changes to the key server playbook since abc1234', output)
        self.assertIn('applying at def5678.', output)
        self.assertEqual(len(self.ran_commands), 1)

    def test_default_applies_with_no_prior_record_and_creates_record(self):
        code, output = self.run_main([], self.new_view, commit='def5678')
        self.assertEqual(code, 0)
        self.assertEqual(self.questions, [])
        self.assertIn('No previous key server record yet; applying and recording the key server settings at def5678', output)
        self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), self.new_view)
        self.assertEqual(len(self.ran_commands), 1)

    def test_review_flag_shows_diff_stops_without_yes_and_applies_on_yes(self):
        self.seed_record(self.old_view, 'abc1234')
        for answer in ('', 'no', 'y'):
            self.questions.clear()
            self.ran_commands.clear()
            with self.subTest(answer=answer):
                with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'Stopped. Nothing ran, and nothing was recorded.'):
                    self.run_main(['--review'], self.new_view, commit='def5678', answer=answer)
                self.assertEqual(len(self.questions), 1)
                self.assertEqual(self.ran_commands, [])
                self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), self.old_view)
        self.questions.clear()
        code, output = self.run_main(['--review'], self.new_view, commit='def5678', answer='yes')
        self.assertEqual(code, 0)
        self.assertEqual(len(self.questions), 1)
        self.assertIn('+   shell.script: "echo updated"', output)
        self.assertEqual((self.record/'key_server_run_view').read_text().split('\n'), self.new_view)
        self.assertEqual(len(self.ran_commands), 1)

    def test_review_combines_with_only_fleet_stages_in_either_order(self):
        for arguments in (['--review', '--only-fleet-stages', 'key_server'],
                          ['--only-fleet-stages', 'key_server', '--review']):
            with self.subTest(arguments=arguments):
                self.seed_record(self.old_view, 'abc1234')
                self.questions.clear()
                self.ran_commands.clear()
                code, output = self.run_main(arguments, self.new_view, commit='def5678', answer='yes')
                self.assertEqual(code, 0)
                self.assertEqual(len(self.questions), 1)
                self.assertIn('+   shell.script: "echo updated"', output)
                self.assertEqual(self.ran_commands[0][0],
                                 [KEY_SERVER_REVIEW.MMX, 'run', 'key_server', '--var', 'key_server_name=key01',
                                  '--only-fleet-stages', 'key_server', '--connection', 'ssh_only',
                                  '--vault-password-file', KEY_SERVER_REVIEW.VAULT_PASSPHRASE])

    def test_unknown_or_duplicate_arguments_are_refused(self):
        bad = [
            ['--unknown'],
            ['--review', '--review'],
            ['--only-fleet-stages'],
            ['--only-fleet-stages', 'bad-stage'],
            ['--only-fleet-stages', 'key_server', '--only-fleet-stages', 'lock'],
            ['--record-the-first-key-server-review', '--review'],
        ]
        for arguments in bad:
            with self.subTest(arguments=arguments):
                with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'Usage: review-and-apply-the-key-server-settings'):
                    self.run_main(arguments, self.new_view)
                self.assertEqual(self.ran_commands, [])

    def test_non_person_accounts_are_refused_in_default_and_review_modes(self):
        for arguments in ([], ['--review']):
            for account in ('', 'root', 'coding-agent', 'servers-mmx'):
                with self.subTest(arguments=arguments, account=account):
                    self.ran_commands.clear()
                    with self.assertRaisesRegex(KEY_SERVER_REVIEW.Stop, 'as yourself, without sudo'):
                        self.run_main(arguments, self.new_view, sudo_user=account)
                    self.assertEqual(self.ran_commands, [])
                    self.assertFalse(self.record.exists())


class StagesAndFailure(unittest.TestCase):
    def test_before_util01_exists_the_update_runs_the_key_servers_own_stages_and_says_so(self):
        only, line = KEY_SERVER_REVIEW.stages_to_run([], util01_exists=False)
        self.assertEqual(only, ['--only-fleet-stages', 'refuse_programs_pinned_without_a_release,key_server_wireguard_preshared_keys,key_server,lock'])
        self.assertEqual(line, 'util01 does not exist yet, so this update skips joining the key server to monitoring. '
                               'The first update after util01 exists does it.')

    def test_once_util01_exists_the_update_runs_every_stage(self):
        self.assertEqual(KEY_SERVER_REVIEW.stages_to_run([], util01_exists=True), ([], None))

    def test_a_stage_the_person_named_stays_as_given(self):
        named = ['--only-fleet-stages', 'key_server']
        self.assertEqual(KEY_SERVER_REVIEW.stages_to_run(named, util01_exists=False), (named, None))

    def test_a_failed_run_ends_with_one_plain_sentence_and_the_exit_code(self):
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            code = KEY_SERVER_REVIEW.run_and_explain_a_failure(['/bin/sh', '-c', 'echo technical line; exit 3'], '/')
        self.assertEqual(code, 3)
        text = output.getvalue()
        self.assertIn(KEY_SERVER_REVIEW.FAILED_REVIEW_SENTENCE, text)
        for answer in ('failed', 'not affected', 'run the update again'):
            self.assertIn(answer, KEY_SERVER_REVIEW.FAILED_REVIEW_SENTENCE)

    def test_a_run_that_works_adds_nothing(self):
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            self.assertEqual(KEY_SERVER_REVIEW.run_and_explain_a_failure(['/bin/sh', '-c', 'exit 0'], '/'), 0)
        self.assertEqual(output.getvalue(), '')


class Question(unittest.TestCase):
    def test_the_question_is_read_from_the_terminal_and_not_from_standard_input(self):
        import pty
        pid, terminal = pty.fork()
        if pid == 0:
            # Standard input is empty: only the terminal holds the answer.
            os.dup2(os.open(os.devnull, os.O_RDONLY), 0)
            try:
                answer = KEY_SERVER_REVIEW.ask_the_person('Type yes: ')
                os._exit(0 if answer == 'yes' else 1)
            except BaseException:
                os._exit(2)
        import time
        seen = b''
        deadline = time.monotonic() + 20
        while b'Type yes: ' not in seen and time.monotonic() < deadline:
            try:
                data = os.read(terminal, 1024)
            except OSError:
                break
            if not data:
                break
            seen += data
        self.assertIn(b'Type yes: ', seen)
        os.write(terminal, b'yes\r')
        status = None
        while status is None and time.monotonic() < deadline:
            done, raw = os.waitpid(pid, os.WNOHANG)
            if done:
                status = os.waitstatus_to_exitcode(raw)
                break
            import select
            if select.select([terminal], [], [], 0.2)[0]:
                try:
                    seen += os.read(terminal, 1024)
                except OSError:
                    pass
        os.close(terminal)
        if status is None:
            os.kill(pid, 9)
            os.waitpid(pid, 0)
        self.assertEqual(status, 0, seen)


if __name__ == '__main__':
    unittest.main()
