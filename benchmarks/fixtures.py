"""Replay the external v0.4.0 unittest cases that exercise the CLI."""
import argparse
import inspect
import json
import os
from pathlib import Path
import subprocess
import sys
import unittest

parser = argparse.ArgumentParser()
parser.add_argument("guidekeeper", type=Path)
parser.add_argument("docdrift_source", type=Path)
args = parser.parse_args()
binary = args.guidekeeper.resolve()
sys.path[:0] = [str(args.docdrift_source), str(args.docdrift_source / "tests")]
from test_docdrift import Fixture

reference = Fixture.cli
calls = 0


def paired(self, *flags):
    global calls
    expected = reference(self, *flags)
    config = self.root / "docdrift.toml"
    if config.is_file():
        (self.root / "guidekeeper.toml").write_bytes(config.read_bytes())
    # Python checks the working tree, including edits after the last commit.
    mapped = ["--affected" if f == "--diff" else f for f in flags]
    result = subprocess.run([binary, "--root", self.root, *mapped], capture_output=True,
                            text=True, env=dict(os.environ, OPENAI_API_KEY=""))
    self.assertEqual(expected.returncode, result.returncode, (flags, result.stderr))
    if "json" in flags and expected.returncode < 2:
        self.assertEqual(json.loads(expected.stdout)["issues"], json.loads(result.stdout)["issues"])
    calls += 1
    return result


if __name__ == "__main__":
    os.environ["OPENAI_API_KEY"] = ""
    Fixture.cli = paired
    cases = [Fixture(name) for name in unittest.defaultTestLoader.getTestCaseNames(Fixture)
             if "self.cli(" in inspect.getsource(getattr(Fixture, name))]
    result = unittest.TextTestRunner().run(unittest.TestSuite(cases))
    print(f"{calls} paired CLI calls")
    raise SystemExit(not result.wasSuccessful() or calls == 0)
