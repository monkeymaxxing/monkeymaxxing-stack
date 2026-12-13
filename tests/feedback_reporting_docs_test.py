"""Doc-contract checks for opt-in Stack friction and bug reporting."""

import pathlib
import sys
import unittest

sys.dont_write_bytecode = True

REPOSITORY = pathlib.Path(__file__).resolve().parent.parent
SKILL_ROOT = REPOSITORY / "skills" / "monkeymaxxing-stack"
FEEDBACK_DOC = SKILL_ROOT / "reporting_feedback.md"


class FeedbackReportingDocsTest(unittest.TestCase):
    def test_reporting_guide_exists_and_states_trust_boundaries(self):
        self.assertTrue(FEEDBACK_DOC.is_file(), "missing skills/monkeymaxxing-stack/reporting_feedback.md")
        text = FEEDBACK_DOC.read_text(encoding="utf-8")
        self.assertIn("https://monkeymaxxing.com/stack-feedback", text)
        self.assertIn("<<'EOF'", text)
        self.assertIn("Never send feedback silently or automatically", text)
        self.assertIn("Never probe or star the user's GitHub account without explicit approval", text)
        self.assertIn("gh api --hostname github.com -X PUT /user/starred/monkeymaxxing/monkeymaxxing-stack", text)
        self.assertIn("Never send secrets or security vulnerabilities", text)
        self.assertIn("https://github.com/monkeymaxxing/monkeymaxxing-stack/security", text)
        self.assertIn('"reply_email"', text)

    def test_finish_screens_offer_opt_in_feedback_and_github_star(self):
        finish_screens = [
            SKILL_ROOT / "one_server" / "systems_repository_template" / "initial_setup" / "05_turn_on_alerts.md",
            SKILL_ROOT / "systems_repository_template" / "initial_setup" / "08_check_that_alerts_reach_your_phone_and_backups_restore.md",
        ]
        for path in finish_screens:
            text = path.read_text(encoding="utf-8")
            self.assertIn("https://github.com/monkeymaxxing/monkeymaxxing-stack", text, f"{path} missing repo star link")
            self.assertIn("support the project", text, f"{path} missing support framing")
            self.assertIn("reporting_feedback.md", text, f"{path} missing reporting_feedback.md reminder")

    def test_router_and_both_setup_guides_link_to_reporting_feedback(self):
        expectations = [
            (SKILL_ROOT / "SKILL.md", "reporting_feedback.md"),
            (SKILL_ROOT / "one_server" / "GUIDE.md", "../reporting_feedback.md"),
            (SKILL_ROOT / "multi_server_guide.md", "reporting_feedback.md"),
        ]
        for path, target in expectations:
            text = path.read_text(encoding="utf-8")
            self.assertIn(target, text, f"{path} does not link to {target}")

    def test_contributing_separates_feedback_from_security_reports(self):
        text = (REPOSITORY / "CONTRIBUTING.md").read_text(encoding="utf-8")
        self.assertIn("https://monkeymaxxing.com/stack-feedback", text)
        self.assertIn("do not use `monkeymaxxing.com/stack-feedback`", text)


if __name__ == "__main__":
    unittest.main()
