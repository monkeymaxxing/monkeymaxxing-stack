#!/usr/bin/env python3
"""Pins the shared contract between the 1-server and multi-server setups.

  python3 tests/shared_app_contract_test.py

Both starting setups live in one repository and ship under one release tag.
These tests verify that:
- both checklists declare setup_shape and the exact same stack_version;
- both templates pin the same Postgres major version and shared tool versions;
- both templates' example app enforces the same core app requirements so
  moving from 1 server to multiple servers needs no app rewrite;
- SKILL.md is a thin router that checks migration intent first, routes by
  setup_shape, and asks stakes questions before recommending a setup.
"""
import pathlib
import re
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[1]
SKILL = ROOT / "skills" / "monkeymaxxing-stack"
MULTI_TEMPLATE = SKILL / "systems_repository_template"
ONE_TEMPLATE = SKILL / "one_server" / "systems_repository_template"

SHARED_APP_REQUIREMENTS = (
    ("stores data only in Postgres and object storage",
     "shop_stores_data_only_in_postgres_and_object_storage",
     "shop_stores_data_only_in_postgres_and_object_storage"),
    ("container image can be rebuilt",
     "shop_container_image_can_be_rebuilt",
     "shop_runs_from_one_containerfile"),
    ("web container listens on PORT",
     "shop_web_container_listens_on_port",
     "shop_listens_on_port_and_answers_its_health_url"),
    ("starts worker processes from WEB_CONCURRENCY",
     "shop_starts_its_worker_processes_from_web_concurrency",
     "shop_sizes_its_workers_from_web_concurrency"),
    ("migrations keep the running release working",
     "shop_migrations_keep_the_running_release_working",
     "shop_migrates_with_one_command_that_keeps_the_running_release_working"),
    ("background jobs run from one command",
     "shop_background_jobs_run_from_one_command",
     "shop_background_jobs_run_from_one_command"),
)


def read(path: pathlib.Path) -> str:
    return path.read_text(encoding="utf-8")


def checklist_value(path: pathlib.Path, key: str) -> str:
    match = re.search(rf'(?m)^{re.escape(key)}:\s*"?([^"\n#]+?)"?\s*(?:#.*)?$', read(path))
    if not match:
        raise AssertionError(f"{path} has no top-level {key}")
    return match.group(1).strip()


def pinned_tool_version(settings_path: pathlib.Path, section: str, tool: str) -> str:
    text = read(settings_path)
    sec_match = re.search(rf'(?m)^  {re.escape(section)}:\n((?:    .*\n| *\n| *#.*\n)*)', text)
    if not sec_match:
        raise AssertionError(f"{settings_path} has no {section} block")
    tool_match = re.search(rf'(?m)^    {re.escape(tool)}:\n      version:\s*"([^"]+)"', sec_match.group(1))
    if not tool_match:
        raise AssertionError(f"{settings_path} has no {section}.{tool}.version")
    return tool_match.group(1)


class SharedAppContractTest(unittest.TestCase):
    def test_both_templates_declare_setup_shape_and_matching_stack_version(self):
        multi_cl = MULTI_TEMPLATE / "monkeymaxxing_stack_checklist.yml"
        one_cl = ONE_TEMPLATE / "monkeymaxxing_stack_checklist.yml"
        self.assertEqual(checklist_value(multi_cl, "setup_shape"), "multi-server")
        self.assertEqual(checklist_value(one_cl, "setup_shape"), "one-server")
        self.assertEqual(
            checklist_value(multi_cl, "stack_version"),
            checklist_value(one_cl, "stack_version"),
            "both templates must ship under the exact same stack_version",
        )

    def test_both_templates_pin_same_postgres_and_shared_tools(self):
        multi_settings = MULTI_TEMPLATE / "mmx_project_settings.yml"
        one_settings = ONE_TEMPLATE / "mmx_project_settings.yml"
        multi_pg = re.search(r'(?m)^\s+postgresql_major_version:\s*(\d+)', read(multi_settings))
        one_pg = re.search(r'(?m)^\s+postgresql_major_version:\s*(\d+)', read(one_settings))
        self.assertIsNotNone(multi_pg)
        self.assertIsNotNone(one_pg)
        self.assertEqual(multi_pg.group(1), one_pg.group(1))
        for tool in ("mmx", "mmwatchdog", "doubleshell"):
            with self.subTest(tool=tool):
                self.assertEqual(
                    pinned_tool_version(multi_settings, "stack_software", tool),
                    pinned_tool_version(one_settings, "one_server_software", tool),
                    f"{tool} version drifted between multi-server and 1-server templates",
                )

    def test_both_templates_enforce_same_core_app_requirements(self):
        multi_text = read(MULTI_TEMPLATE / "monkeymaxxing_stack_checklist.yml")
        one_text = read(ONE_TEMPLATE / "monkeymaxxing_stack_checklist.yml")
        for label, multi_id, one_id in SHARED_APP_REQUIREMENTS:
            with self.subTest(requirement=label):
                self.assertRegex(multi_text, rf'(?m)^\s+- id: {re.escape(multi_id)}$')
                self.assertRegex(one_text, rf'(?m)^\s+- id: {re.escape(one_id)}$')

    def test_both_templates_share_example_app_contract_fields(self):
        multi_settings = read(MULTI_TEMPLATE / "mmx_project_settings.yml")
        one_settings = read(ONE_TEMPLATE / "mmx_project_settings.yml")
        for key in (
            "image:",
            "database_name:",
            "health_url_path:",
            "asset_directory:",
            "migration_command:",
            "jobs_command:",
            "production_uploads_r2_bucket:",
            "env:",
            "secrets_from_vault:",
            "restore_drill_check_queries:",
        ):
            with self.subTest(key=key):
                self.assertRegex(multi_settings, rf'(?m)^\s+{re.escape(key)}')
                self.assertRegex(one_settings, rf'(?m)^\s+{re.escape(key)}')

    def test_skill_router_contract(self):
        skill_text = read(SKILL / "SKILL.md")
        fm = re.match(r"\A---\n(.*?)\n---\n", skill_text, re.S)
        self.assertIsNotNone(fm, "SKILL.md must begin with YAML front matter")
        fields = dict(re.findall(r"(?m)^([a-z_]+): (.+)$", fm.group(1)))
        self.assertEqual(fields.get("name"), "monkeymaxxing-stack")
        desc = fields.get("description", "").strip()
        self.assertGreater(len(desc), 100)
        self.assertLessEqual(len(desc), 1024)
        self.assertIn("monkeymaxxing_stack_checklist.yml", desc)
        # Router keeps migration-intent check before ordinary setup_shape routing.
        migration_pos = skill_text.index("move_from_one_server.md")
        ordinary_pos = skill_text.index("If `setup_shape: one-server`")
        self.assertLess(migration_pos, ordinary_pos, "migration-intent routing must come before ordinary setup_shape routing")
        # Both target guides exist.
        self.assertTrue((SKILL / "multi_server_guide.md").is_file())
        self.assertTrue((SKILL / "one_server" / "GUIDE.md").is_file())
        self.assertTrue((MULTI_TEMPLATE / "operating_guides" / "move_from_one_server.md").is_file())
        self.assertTrue((SKILL / "one_server" / "worker" / "outside_alarm_worker.js").is_file())
        # One-server template AGENTS.md mirrors the migration-intent pointer.
        one_agents = read(ONE_TEMPLATE / "AGENTS.md")
        self.assertIn("move_from_one_server.md", one_agents)
        # One-server setup files point to one_server/ paths relative to SKILL.md,
        # never to the multi-server systems_repository_template/ beside SKILL.md.
        step1 = read(ONE_TEMPLATE / "initial_setup" / "01_answer_two_questions.md")
        self.assertIn("one_server/systems_repository_template/", step1)
        self.assertNotIn("`systems_repository_template/` beside the installed skill's `SKILL.md`", step1)
        step3 = read(ONE_TEMPLATE / "initial_setup" / "03_create_your_server_and_cloudflare.md")
        self.assertIn("one_server/worker/outside_alarm_worker.js", step3)
        one_guide = read(SKILL / "one_server" / "GUIDE.md")
        self.assertNotIn("Use the Monkeymaxxing Stack skill, not this one.", one_guide)


if __name__ == "__main__":
    unittest.main()
