import contextlib
import io
import os
import tempfile
import unittest
from pathlib import Path

from opngw_skills import main, skills


class Installer(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        before = os.getcwd()
        self.addCleanup(os.chdir, before)
        os.chdir(work.name)

    def run_command(self, *args):
        out = io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
            code = main(list(args))
        return code, out.getvalue()

    def test_add_update_remove(self):
        code, out = self.run_command("add")
        self.assertEqual(code, 0, out)
        for base in (".agents", ".claude"):
            installed = {p.name for p in Path(base, "skills").iterdir()}
            self.assertEqual(installed, set(skills()))
        setup = Path(".claude/skills/opngw-app/scripts/doctor.sh")
        self.assertTrue(os.access(setup, os.X_OK))

        code, out = self.run_command("add")
        self.assertEqual(code, 0)
        self.assertNotIn("added", out)

        # A changed copy stays with add and is replaced by update.
        changed = Path(".claude/skills/opngw/SKILL.md")
        changed.write_text(changed.read_text() + "changed\n")
        Path(".claude/skills/opngw/old.md").write_text("from an older version")
        self.assertEqual(self.run_command("add", "opngw")[0], 1)
        self.assertIn("changed", changed.read_text())
        self.assertEqual(self.run_command("update")[0], 0)
        self.assertNotIn("changed", changed.read_text())
        self.assertFalse(Path(".claude/skills/opngw/old.md").exists())

        self.assertEqual(self.run_command("remove", "-a", "claude")[0], 0)
        self.assertEqual(list(Path(".claude/skills").iterdir()), [])
        self.assertTrue(Path(".agents/skills/opngw").is_dir())

    def test_update_installs_nothing_new(self):
        self.run_command("add", "opngw", "-a", "claude")
        self.run_command("update")
        self.assertEqual([p.name for p in Path(".claude/skills").iterdir()], ["opngw"])
        self.assertFalse(Path(".agents").exists())

    def test_foreign_directories_and_links_stay(self):
        foreign = Path(".claude/skills/opngw")
        foreign.mkdir(parents=True)
        (foreign / "SKILL.md").write_text("---\nname: something-else\n---\n")
        for command in ("add", "update", "remove"):
            self.assertEqual(self.run_command(command, "opngw", "-a", "claude")[0], 1, command)
        self.assertIn("something-else", (foreign / "SKILL.md").read_text())

        Path("shared").mkdir()
        link = Path(".claude/skills/opngw-app")
        link.symlink_to(Path("shared").resolve())
        for command in ("update", "remove"):
            self.assertEqual(self.run_command(command, "opngw-app", "-a", "claude")[0], 0)
        self.assertTrue(link.is_symlink())
        self.assertEqual(list(Path("shared").iterdir()), [])

    def test_unknown_skill_and_directory(self):
        self.assertEqual(self.run_command("add", "nope")[0], 2)
        self.assertEqual(self.run_command("add", "opngw", "--dir", "here")[0], 0)
        self.assertTrue(Path("here/opngw/SKILL.md").is_file())
        self.assertIn("opngw-config", self.run_command("list")[1])


if __name__ == "__main__":
    unittest.main()
