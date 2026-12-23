"""Promptfoo python assert, layer 2: the case's deterministic grader from eval/graders.py."""
import shutil
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "eval"))
from graders import GRADERS  # noqa: E402


def get_assert(output, context):
    sandbox = Path(context["providerResponse"]["metadata"]["sandbox"])
    transcript = Path(f"{sandbox}.jsonl").read_text(encoding="utf-8")
    problems = GRADERS[context["vars"]["case"]](sandbox, transcript)
    if not problems:  # a red sandbox stays on disk so you can look inside
        shutil.rmtree(sandbox)
        Path(f"{sandbox}.jsonl").unlink()
    return {"pass": not problems, "score": 0.0 if problems else 1.0, "reason": "; ".join(problems) or "facts hold"}
