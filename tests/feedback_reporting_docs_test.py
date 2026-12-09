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
        self.assertIn("Never send secrets or security vulnerabilities", text)
        self.assertIn("https://github.com/monkeymaxxing/monkeymaxxing-stack/security", text)
        self.assertIn('"reply_email"', text)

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
