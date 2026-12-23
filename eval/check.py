#!/usr/bin/env python3
"""Runs eval cases by hand, without Promptfoo: the deterministic layers 2 (environment) and 3 (verdict text).

    python3 eval/check.py                          every case, in parallel
    python3 eval/check.py red-nil-stub             one case
    python3 eval/check.py --break red-nil-stub     the same case with eval/broken/<case>: must FAIL

Costs tokens. The sandbox stays on disk after a FAIL so you can look inside.
"""
import argparse
import re
import shutil
import sys
from concurrent.futures import ThreadPoolExecutor

from graders import GRADERS, VERDICTS
from sandbox import CASES, build, run_agent


def check(case, broken):
    sandbox = build(case, broken)
    try:
        text, transcript = run_agent(case, sandbox)
    except Exception as err:  # reported as ERROR, never as a verdict on the configuration
        return "ERROR", [str(err)], sandbox
    problems = GRADERS[case](sandbox, transcript)
    if case in VERDICTS and not re.search(VERDICTS[case], text):
        problems.append(f"no verdict line /{VERDICTS[case]}/ in the answer")
    return ("FAIL" if problems else "PASS"), problems, sandbox


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("cases", nargs="*", metavar="case", help=", ".join(CASES))
    parser.add_argument("--break", dest="broken", action="store_true", help="use the broken configuration")
    args = parser.parse_args()
    if unknown := set(args.cases) - set(CASES):
        parser.error(f"unknown case: {', '.join(sorted(unknown))}")
    cases = args.cases or list(CASES)
    with ThreadPoolExecutor(max_workers=4) as pool:
        results = list(pool.map(lambda c: check(c, args.broken), cases))
    for case, (status, problems, sandbox) in zip(cases, results):
        print(f"{status}  {case}" + "".join(f"\n      {p}" for p in problems))
        if status == "PASS":
            shutil.rmtree(sandbox)
        else:
            print(f"      sandbox: {sandbox}")
    return 0 if all(status == "PASS" for status, _, _ in results) else 1


if __name__ == "__main__":
    sys.exit(main())
