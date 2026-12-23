"""Promptfoo provider: builds the case's sandbox and runs the agent (eval/sandbox.py). BREAK=1 uses eval/broken."""
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "eval"))
from sandbox import build, git, run_agent  # noqa: E402


def call_api(prompt, options, context):
    case = context["vars"]["case"]
    try:
        sandbox = build(case, broken=bool(os.environ.get("BREAK")))
        text, transcript = run_agent(case, sandbox)
        diff = git(sandbox, "diff", "eval-base", "HEAD")
    except Exception as err:
        return {"error": str(err)}  # an ERROR row, not a red verdict on the configuration
    # Next to the sandbox, not inside it: the graders check that the tree is clean.
    Path(f"{sandbox}.jsonl").write_text(transcript, encoding="utf-8")
    output = text + (f"\n\n=== COMMITTED DIFF ===\n{diff}" if diff else "")
    return {"output": output, "metadata": {"sandbox": str(sandbox)}}
