"""Installs the opngw agent skills (the same files as `npx skills add benouarets-dev/opngw-skills`)."""

import argparse
import filecmp
import os
import shutil
import sys
import tempfile
from pathlib import Path

# Directories agents read skills from: `.agents` is shared by many agents (Codex, Cursor, Gemini CLI,
# Amp, …), Claude Code has its own.
AGENTS = {"universal": ".agents/skills", "claude": ".claude/skills"}
PACKAGE = Path(__file__).resolve().parent


class Refused(Exception):
    """A directory that is not ours is never replaced."""


def skills() -> dict[str, Path]:
    """The skills of this package (in a checkout: of the repository)."""
    bundled = PACKAGE / "skills"
    source = bundled if bundled.is_dir() else PACKAGE.parent
    return {file.parent.name: file.parent for file in sorted(source.glob("*/SKILL.md"))}


def front(skill: Path, key: str) -> str:
    """A field of the frontmatter, or an empty text."""
    try:
        lines = (skill / "SKILL.md").read_text(encoding="utf-8").splitlines()
    except OSError:
        return ""
    for line in lines[1:]:
        if line == "---":
            break
        name, _, value = line.strip().partition(": ")
        if name == key:
            return value.strip('"')
    return ""


def same(a: Path, b: Path) -> bool:
    compared = filecmp.dircmp(a, b)
    if compared.left_only or compared.right_only or compared.funny_files:
        return False
    _, mismatch, errors = filecmp.cmpfiles(a, b, compared.common_files, shallow=False)
    return not mismatch and not errors and all(same(a / d, b / d) for d in compared.common_dirs)


def check_ours(target: Path) -> None:
    if front(target, "name") != target.name:
        raise Refused(f"{target} is not the skill {target.name}, not touched")


def install(source: Path, target: Path) -> None:
    """Replaces `target` in one step, so an interrupted run leaves no half skill."""
    target.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=target.parent, prefix=".opngw-") as work:
        new, old = Path(work, "new"), Path(work, "old")
        shutil.copytree(source, new, ignore=shutil.ignore_patterns("__pycache__", "node_modules"))
        if target.exists():
            os.rename(target, old)
        os.rename(new, target)


def targets(args: argparse.Namespace) -> list[Path]:
    if args.dir:
        return [args.dir]
    base = Path.home() if args.globally else Path.cwd()
    return [base / AGENTS[agent] for agent in args.agent or AGENTS]


def apply(args: argparse.Namespace, available: dict[str, Path]) -> int:
    unknown = [name for name in args.skills if name not in available]
    if unknown:
        print(f"unknown skill: {', '.join(unknown)}", file=sys.stderr)
        return 2
    failed = False
    for directory in targets(args):
        for name in args.skills or available:
            source, target = available[name], directory / name
            try:
                if target.is_symlink():
                    # Linked by `npx skills` to the shared copy, which is updated itself.
                    print(f"linked     {target}")
                elif args.command == "remove":
                    if target.exists():
                        check_ours(target)
                        shutil.rmtree(target)
                        print(f"removed    {target}")
                elif not target.exists():
                    if args.command == "add":
                        install(source, target)
                        print(f"added      {target}")
                elif same(source, target):
                    print(f"unchanged  {target}")
                elif args.command == "update":
                    check_ours(target)
                    install(source, target)
                    print(f"updated    {target}")
                else:
                    raise Refused(f"{target} differs, use update to replace it")
            except (Refused, OSError) as error:
                print(f"error      {error}", file=sys.stderr)
                failed = True
    return int(failed)


def parser() -> argparse.ArgumentParser:
    root = argparse.ArgumentParser(prog="opngw-skills", description=__doc__)
    commands = root.add_subparsers(dest="command", required=True)
    commands.add_parser("list", help="show the skills of this version")
    for command, text in [
        ("add", "install skills (all without names)"),
        ("update", "replace installed skills by the ones of this version"),
        ("remove", "remove installed skills"),
    ]:
        sub = commands.add_parser(command, help=text)
        sub.add_argument("skills", nargs="*", metavar="SKILL")
        sub.add_argument("-g", "--global", dest="globally", action="store_true",
                         help="for the user instead of the current project")
        sub.add_argument("-a", "--agent", action="append", choices=AGENTS,
                         help="only for these agents (default: all)")
        sub.add_argument("--dir", type=Path, help="another skills directory")
    return root


def main(argv: list[str] | None = None) -> int:
    args = parser().parse_args(argv)
    available = skills()
    if args.command == "list":
        for name, path in available.items():
            print(f"{name} {front(path, 'version')} – {front(path, 'description')}")
        return 0
    return apply(args, available)
