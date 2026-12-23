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

calls = 0


class PairedFixture(Fixture):
    def setUp(self):
        super().setUp()
        self.baselines = {}

    def commit(self):
        rev = super().commit()
        result = super().cli("--format", "json")
        self.baselines[rev] = json.loads(result.stdout)["issues"]
        return rev

    def cli(self, *flags):
        global calls
        expected = super().cli(*flags)
        config = self.root / "docdrift.toml"
        if config.is_file():
            (self.root / "guidekeeper.toml").write_bytes(config.read_bytes())
        result = subprocess.run([binary, *flags, self.root], capture_output=True,
                                text=True, env=dict(os.environ, OPENAI_API_KEY=""))
        status = expected.returncode
        if "json" in flags and expected.returncode < 2:
            issues = json.loads(expected.stdout)["issues"]
            if "--diff" in flags:
                # Docdrift also reports old findings in changed files. The fixture
                # guides stay in place, so exact matching is sufficient here.
                base = flags[flags.index("--diff") + 1]
                issues = [i for i in issues if i not in self.baselines[base]]
                status = int(any(i["severity"] != "advisory" for i in issues))
            self.assertEqual(issues, json.loads(result.stdout)["issues"])
        self.assertEqual(status, result.returncode, (flags, result.stderr))
        calls += 1
        # The original tests assert Docdrift's own diff semantics.
        return expected if "--diff" in flags else result


if __name__ == "__main__":
    os.environ["OPENAI_API_KEY"] = ""
    cases = [PairedFixture(name) for name in unittest.defaultTestLoader.getTestCaseNames(Fixture)
             if "self.cli(" in inspect.getsource(getattr(Fixture, name))]
    result = unittest.TextTestRunner().run(unittest.TestSuite(cases))
    print(f"{calls} paired CLI calls")
    raise SystemExit(not result.wasSuccessful() or calls == 0)
