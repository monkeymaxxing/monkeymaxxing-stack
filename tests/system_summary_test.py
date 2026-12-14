#!/usr/bin/env python3
"""Tests for the multi-server Stack's system summary wiring on util01."""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

REPO = Path(__file__).resolve().parents[1]
TEMPLATE = REPO / 'skills/monkeymaxxing-stack/systems_repository_template'
UTIL_ROLE = TEMPLATE / 'roles/util_server/main.yml'
RECORDER = TEMPLATE / 'roles/util_server/files/record_system_summary_check'
MMHOTLINE_SETTINGS = TEMPLATE / 'mmhotline_settings.yml'


def extract_job_script(job_name: str) -> str:
    text = UTIL_ROLE.read_text()
    marker = f'      name: {job_name}\n'
    after = text.split(marker, 1)[1]
    script_part = after.split('      script: |\n', 1)[1]
    lines = []
    for line in script_part.splitlines():
        if line and not line.startswith('        '):
            break
        lines.append(line[8:] if line.startswith('        ') else '')
    return '\n'.join(lines) + '\n'


class SystemSummaryStackTest(unittest.TestCase):
    def test_mmhotline_settings_enables_system_summary(self):
        text = MMHOTLINE_SETTINGS.read_text()
        self.assertIn('system_summary:\n  every_days: 7', text)
        self.assertIn('  weekday: 1', text)
        self.assertIn('  hour: 9\n  minute: 0\n  use_triage_agent: true', text)
        task_file = TEMPLATE / 'system_summary_task.md'
        self.assertTrue(task_file.is_file(), 'system_summary_task.md must exist in the multi-server template')
        task_text = task_file.read_text()
        self.assertIn('talking_with_the_team.md', task_text)
        self.assertIn('Recommendations ready for 1-click approval', task_text)
        self.assertIn('propose-change', (TEMPLATE / 'triage_agent_rules.md').read_text())
        self.assertIn('propose-change', (TEMPLATE / 'scheduled_software_review_task.md').read_text())

    def test_util_role_installs_exact_match_sudoers_and_recorder(self):
        role = UTIL_ROLE.read_text()
        self.assertIn('path: /usr/local/bin/record_system_summary_check', role)
        self.assertIn('path: /etc/sudoers.d/mmhotline-records-system-summary', role)
        self.assertIn(
            'content: "mmhotline ALL=(root) NOPASSWD: /usr/local/bin/mmhotline system-summary record --stdin\\n"',
            role,
        )
        self.assertIn('id: remove_the_weekly_maintenance_summary_check_while_it_is_turned_off', role)
        self.assertIn('mmhotline system-summary remove-check --check-id weekly_maintenance', role)
        self.assertTrue(os.access(RECORDER, os.X_OK), 'record_system_summary_check must be executable')

    def test_recorder_emits_valid_json_and_never_fails_caller(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            bin_dir = root / 'bin'
            bin_dir.mkdir()
            captured = root / 'stdin.json'
            fake_sudo = bin_dir / 'sudo'
            fake_sudo.write_text(
                f'#!/usr/bin/env bash\ncat > {str(captured)!r}\nexit 1\n'
            )
            fake_sudo.chmod(0o755)
            fake_mmhotline = root / 'mmhotline'
            fake_mmhotline.write_text('#!/usr/bin/env bash\nexit 0\n')
            fake_mmhotline.chmod(0o755)

            script_copy = root / 'record_system_summary_check'
            script_copy.write_text(
                RECORDER.read_text().replace('/usr/local/bin/mmhotline', str(fake_mmhotline))
            )
            script_copy.chmod(0o755)

            result = subprocess.run(
                [str(script_copy), 'restore_drill', 'Restore drill', 'ok', 'Passed in 120s', '8'],
                env={**os.environ, 'PATH': f'{bin_dir}:{os.environ["PATH"]}'},
                capture_output=True,
                text=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            payload = json.loads(captured.read_text())
            self.assertEqual(
                payload,
                {
                    'check_id': 'restore_drill',
                    'label': 'Restore drill',
                    'status': 'ok',
                    'summary': 'Passed in 120s',
                    'expected_every_days': 8,
                },
            )

            # Long multi-line summary is sanitized and clamped under MMHotline's 300-rune limit.
            long_summary = 'line1\nline2\t' + ('x' * 400)
            result = subprocess.run(
                [str(script_copy), 'uploads_backup', 'Uploads backup', 'failed', long_summary, '2'],
                env={**os.environ, 'PATH': f'{bin_dir}:{os.environ["PATH"]}'},
                capture_output=True,
                text=True,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            clamped = json.loads(captured.read_text())
            self.assertLessEqual(len(clamped['summary']), 290)
            self.assertNotIn('\n', clamped['summary'])
            self.assertTrue(clamped['summary'].endswith('...'))

    def _run_util_job(self, job_name: str, *, mmx_exit: int = 0, locked_out: bool = False,
                      drill_result: dict | None = None, ended_early: str | None = None):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / 'systems_repository').mkdir()
            (root / 'restore_drill').mkdir()
            (root / 'weekly_maintenance').mkdir()
            (root / 'etc_mmhotline').mkdir()
            if locked_out:
                (root / 'etc_mmhotline' / 'everyone-locked-out').write_text('locked\n')
            if drill_result is not None:
                (root / 'restore_drill' / 'latest_result.json').write_text(json.dumps(drill_result))
            if ended_early is not None:
                (root / 'weekly_maintenance' / 'ended_early_because').write_text(ended_early + '\n')

            bin_dir = root / 'bin'
            bin_dir.mkdir()
            recorded_file = root / 'recorded.json'

            def write_bin(name: str, body: str):
                p = bin_dir / name
                p.write_text('#!/usr/bin/env bash\n' + body + '\n')
                p.chmod(0o755)

            write_bin('record_system_summary_check',
                      f'jq -nc --arg id "$1" --arg label "$2" --arg status "$3" --arg summary "$4" --arg days "${{5:-8}}" '
                      f'\'{{check_id:$id,label:$label,status:$status,summary:$summary,expected_every_days:($days|tonumber)}}\' '
                      f'> {str(recorded_file)!r}')
            write_bin('find_the_trusted_commit_of_the_systems_repository',
                      'exit 3' if locked_out else 'echo abcdef1234567890abcdef1234567890abcdef12')
            write_bin('flock', 'exit 0')
            write_bin('git',
                      'if [ "$1" = "status" ]; then exit 0; fi\n'
                      'if [ "$1" = "symbolic-ref" ]; then echo main; exit 0; fi\n'
                      'if [ "$1" = "merge-base" ]; then exit 0; fi\n'
                      'exit 0')
            write_bin('mmx',
                      'if [ "$1" = "nodes" ]; then echo \'{"groups":{"database_servers":["db01"]}}\'; exit 0; fi\n'
                      f'exit {mmx_exit}')

            script = (
                extract_job_script(job_name)
                .replace('/var/lib/mmhotline', str(root))
                .replace('/var/lib/restore_drill', str(root / 'restore_drill'))
                .replace('/var/lib/weekly_maintenance', str(root / 'weekly_maintenance'))
                .replace('/etc/mmhotline', str(root / 'etc_mmhotline'))
            )
            result = subprocess.run(
                ['bash', '-c', script],
                cwd=root,
                env={**os.environ, 'PATH': f'{bin_dir}:{os.environ["PATH"]}', 'JOB_NAME': job_name},
                capture_output=True,
                text=True,
            )
            recorded = json.loads(recorded_file.read_text()) if recorded_file.exists() else None
            return result, recorded

    def test_restore_drill_records_passed_gave_way_locked_out_and_failed(self):
        res, rec = self._run_util_job(
            'weekly_database_restore_drill',
            mmx_exit=0,
            drill_result={'passed': True, 'restore_duration_seconds': 138, 'seconds_of_writes_missing_at_most': 14},
        )
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(rec['check_id'], 'restore_drill')
        self.assertEqual(rec['status'], 'ok')
        self.assertIn('138s', rec['summary'])
        self.assertIn('14s writes', rec['summary'])

        res, rec = self._run_util_job(
            'weekly_database_restore_drill',
            mmx_exit=1,
            drill_result={'passed': False, 'started_at': '2099-01-01T00:00:00Z', 'gave_way_to': 'triage', 'attempt_dir': None},
        )
        self.assertEqual(res.returncode, 75, res.stderr)
        self.assertEqual(rec['status'], 'skipped')
        self.assertIn('Gave way', rec['summary'])

        res, rec = self._run_util_job('weekly_database_restore_drill', locked_out=True)
        self.assertEqual(res.returncode, 0)
        self.assertEqual(rec['status'], 'skipped')
        self.assertIn('locked out', rec['summary'])

        res, rec = self._run_util_job('weekly_database_restore_drill', mmx_exit=1)
        self.assertEqual(res.returncode, 1)
        self.assertEqual(rec['status'], 'failed')

    def test_weekly_maintenance_records_ok_ended_early_locked_out_and_failed(self):
        res, rec = self._run_util_job('weekly_maintenance', mmx_exit=0)
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(rec['check_id'], 'weekly_maintenance')
        self.assertEqual(rec['status'], 'ok')

        res, rec = self._run_util_job('weekly_maintenance', mmx_exit=1, ended_early='gives way to MMHotline')
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(rec['status'], 'skipped')
        self.assertIn('gives way to MMHotline', rec['summary'])

        res, rec = self._run_util_job('weekly_maintenance', locked_out=True)
        self.assertEqual(res.returncode, 0)
        self.assertEqual(rec['status'], 'skipped')

        res, rec = self._run_util_job('weekly_maintenance', mmx_exit=1)
        self.assertEqual(res.returncode, 1)
        self.assertEqual(rec['status'], 'failed')


if __name__ == '__main__':
    unittest.main()
