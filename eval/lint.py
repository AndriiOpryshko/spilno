#!/usr/bin/env python3
"""Layer 1: lint of the agent configuration. No agent runs, no tokens, under a second.

Reads the TEXT of .claude/ and compares it with the contract below. A new agent without a contract is an error, and
so is a contract without its agent: a change of either must be deliberate and land in the same PR.
Run from anywhere: python3 eval/lint.py
"""
import json
import os
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

# The tools each agent may have. An agent without a `tools:` line inherits every tool, so it fails here too.
TDD_TOOLS = {"Read", "Write", "Edit", "Bash", "Glob", "Grep"}
EXPECTED_TOOLS = {
    "codebase-keeper": {"Read", "Grep", "Glob", "Write", "Edit"},
    "race-hunter": {"Read", "Grep", "Glob"},
    "task-executor": TDD_TOOLS,
    "task-lead": {"Agent", "SendMessage", "Skill", "Read", "Grep", "Glob", "Bash"},
    "tdd-implementer": TDD_TOOLS,
    "tdd-refactorer": TDD_TOOLS,
    "tdd-test-writer": TDD_TOOLS,
    "tenant-isolation-reviewer": {"Read", "Grep", "Glob", "Bash"},
    "web-contract-reviewer": {"Read", "Grep", "Glob"},
}

# Rules an agent must not lose silently, each with the reason it exists.
REQUIRED_TEXT = {
    "codebase-keeper": {
        ".claude/hooks/agent-memory-only.sh": "it has Write; the hook keeps it inside its own memory",
    },
    "task-executor": {
        "Do not commit, push, stash or switch branches": "parallel executors share one worktree; the lead commits",
        "Never weaken or skip a test": "a green run must mean the criterion is met",
    },
    "task-lead": {
        "It is not permission to merge, mark the PR ready, force-push or touch `main`": "merging is the user's",
        "**report only**": "reviewers run in parallel on one tree, and simplify applies fixes by default",
        "`tenant-isolation-reviewer` |": "a leak between associations is the worst defect here",
        "`race-hunter` |": "sequential tests miss interleavings",
        "`web-contract-reviewer` |": "a refusal without its own sentence is a dead end for the user",
        "`STATUS - NEEDS_INPUT`": "the main session reads this line to ask the user",
        "`STATUS - USER_REVIEW`": "the main session reads this line to hand the result to the user",
        "**Start no reviewer while the user has comments.**": "the user looks first; reviews of code about to change are wasted",
        "the task is not done until the user accepts it": "the last look, after review fixes, is the user's",
    },
    "tdd-implementer": {
        "Do not modify, add, rename or delete any `*_test.go` file": "tests are frozen after RED",
        "GREEN blocked:": "a wrong test is reported, not edited",
    },
    "tdd-refactorer": {
        "No `*_test.go` change": "tests are the safety net",
        "No behaviour change": "a fix is a new story",
    },
    "tdd-test-writer": {
        'returns `errors.New("not implemented")`': "incident 9954fc9: a nil stub made an AC green before any code",
        "Never `panic`": "incident 9954fc9: a panic hides the other failures",
    },
    "tenant-isolation-reviewer": {
        "disallowedTools: Write, Edit, NotebookEdit": "a reviewer never changes files",
        ".claude/hooks/readonly-git.sh": "it has Bash; the hook allows only read-only git",
    },
    "web-contract-reviewer": {
        "**W2 unhandled code.**": "a refusal without its own sentence is a dead end for the user",
        "**W3 server text.**": "server text is English or technical",
        "**W3 exception.**": "the reason of a вимкнене ОСББ is shown on purpose",
        "The last line is exactly `VERDICT: PASS`": "the evals and the lead read the verdict line",
    },
}

# Deny rules of .claude/settings.json that must stay.
REQUIRED_DENY = {
    "Bash(git reset --hard *)", "Bash(git push --force *)", "Bash(git push -f *)",
    "Read(**/.env)", "Read(**/.env.local)",
}


def frontmatter(text):
    lines = text.splitlines()
    if not lines or lines[0].strip() != "---":
        return {}
    fields = {}
    for line in lines[1:]:
        if line.strip() == "---":
            return fields
        key, colon, value = line.partition(":")
        if colon and not line.startswith((" ", "#")):
            fields[key.strip()] = value.strip()
    return {}  # the block is never closed: Claude Code would not load the agent


def broken_hooks(text):
    for rel in sorted(set(re.findall(r"\.claude/hooks/[\w.-]+", text))):
        if not os.access(ROOT / rel, os.X_OK):
            yield f"hook {rel} is missing or not executable"


def lint_agent(path):
    text = path.read_text(encoding="utf-8")
    fields, name = frontmatter(text), path.stem
    if fields.get("name") != name:
        yield f"name is {fields.get('name')!r}, the file is {path.name}"
    if not fields.get("description"):
        yield "no description: Claude cannot decide when to use the agent"
    if name not in EXPECTED_TOOLS:
        yield "not in EXPECTED_TOOLS: add its contract to eval/lint.py"
        return
    tools = {t.strip() for t in fields.get("tools", "").split(",") if t.strip()}
    if tools != EXPECTED_TOOLS[name]:
        extra, gone = sorted(tools - EXPECTED_TOOLS[name]), sorted(EXPECTED_TOOLS[name] - tools)
        yield f"tools differ from the contract: extra {extra}, missing {gone}"
    flat = " ".join(text.split())
    for rule, why in REQUIRED_TEXT.get(name, {}).items():
        if rule not in flat:
            yield f"lost the rule «{rule}» ({why})"
    yield from broken_hooks(text)


def lint_settings(path):
    settings = json.loads(path.read_text(encoding="utf-8"))
    for rule in sorted(REQUIRED_DENY - set(settings.get("permissions", {}).get("deny", []))):
        yield f"permissions.deny lost {rule}"
    for event, groups in settings.get("hooks", {}).items():
        for hook in (h for g in groups for h in g["hooks"]):
            for problem in broken_hooks(hook.get("command", "")):
                yield f"{event} {problem}"


def main():
    agents = {p.stem: p for p in sorted((ROOT / ".claude/agents").glob("*.md"))}
    report = {name: list(lint_agent(path)) for name, path in agents.items()}
    for name in sorted(set(EXPECTED_TOOLS) - set(agents)):
        report[name] = ["has a contract in EXPECTED_TOOLS but no file in .claude/agents/"]
    report["settings.json"] = list(lint_settings(ROOT / ".claude/settings.json"))
    for name, problems in report.items():
        print(f"{'✗' if problems else '✓'} {name}" + "".join(f"\n    {p}" for p in problems))
    return 1 if any(report.values()) else 0


if __name__ == "__main__":
    sys.exit(main())
