"""Test Guidekeeper in disposable clones. Never run project code."""
import argparse
import ast
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

args = argparse.ArgumentParser()
args.add_argument("guidekeeper", type=Path)
args.add_argument("--cache", type=Path, help="optional local clones named owner__project")
opts = args.parse_args()
binary = opts.guidekeeper.resolve()
env = dict(os.environ, GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
           GIT_TERMINAL_PROMPT="0")

def git(root, *args):
    return subprocess.check_output([
        "git", "-c", "core.hooksPath=" + os.devnull, "-c", "user.name=QA",
        "-c", "user.email=qa@example.invalid", *args
    ], cwd=root, env=env, text=True).strip()

def scan(root, *flags):
    run = subprocess.run([binary, "--format", "json", *flags], cwd=root,
                         capture_output=True, env=env, text=True, timeout=180)
    if run.returncode not in (0, 1):
        raise RuntimeError(run.stderr)
    issues = json.loads(run.stdout)["issues"]
    status = int(any(i["severity"] != "advisory" for i in issues))
    assert run.returncode == status, (flags, run.returncode, issues)
    return issues

def source(root):
    # Pick an existing declaration that occurs only once in a small source file.
    patterns = {
        ".py": r"^def (\w+)\(",
        ".go": r"^func (\w+)\(",
        ".rs": r"^(?:pub )?fn (\w+)\(",
        ".ts": r"^(?:export )?function (\w+)\(",
        ".js": r"^(?:export )?function (\w+)\(",
    }
    for name in git(root, "ls-files", "-z").split("\0"):
        file = root / name
        if file.suffix not in patterns or not re.fullmatch(r"[\w./-]+", name):
            continue
        if file.is_symlink() or not file.is_file() or file.stat().st_size > 20000:
            continue
        text = file.read_text(errors="replace")
        # Source-looking strings (e.g. Rich's example snippets) aren't declarations.
        if file.suffix == ".py":
            try:
                definitions = {node.name for node in ast.parse(text).body
                               if isinstance(node, ast.FunctionDef)}
            except SyntaxError:
                continue
        for symbol in re.findall(patterns[file.suffix], text, re.M):
            if file.suffix == ".py" and symbol not in definitions:
                continue
            if symbol.isascii() and len(symbol) >= 4 and text.count(symbol) == 1 and symbol != "main":
                return name, symbol
    raise ValueError("no simple declaration found")

def exercise(root, project, sha):
    git(root, "init", "-q")
    url = "https://github.com/" + project + ".git"
    if opts.cache:
        url = str((opts.cache / project.replace("/", "__")).resolve())
    git(root, "fetch", "-q", "--depth=1", url, sha)
    git(root, "checkout", "-q", "--detach", sha)
    original = scan(root)
    name, symbol = source(root)
    qa = root / "guidekeeper-qa"
    qa.mkdir()
    guide = qa / "AGENTS.md"
    guide.write_text(
        "Read `./old.md`.\n"
        f"`{symbol}()` is defined in `../{name}`.\n"
        "Run `npm run removed`.\n"
        "Read `./kept.md`.\n"
        "See [kept](./kept.md).\n"
        "Run `npm run kept`.\n"
        "Use `pytest tests/kept.py`.\n"
        f"Read `../{name}`.\n"
    )
    (qa / "old.md").write_text("move me")
    (qa / "kept.md").write_text("unchanged")
    (qa / "tests").mkdir()
    (qa / "tests/kept.py").write_text("raise Exception('must never run')")
    manifest = qa / "package.json"
    manifest.write_text('{"scripts":{"removed":"exit 1","kept":"exit 1"}}')
    git(root, "add", "-f", "guidekeeper-qa")
    git(root, "commit", "-qm", "Add guide")
    base = git(root, "rev-parse", "HEAD")
    before = scan(root)
    assert before == original, (name, symbol, before, original)
    (qa / "old.md").rename(qa / "new.md")
    file = root / name
    replacement = symbol + "V2"
    file.write_bytes(file.read_bytes().replace(symbol.encode(), replacement.encode()))
    manifest.write_text('{"scripts":{"kept":"exit 1"}}')
    git(root, "add", "-u")
    git(root, "add", "-f", "guidekeeper-qa/new.md")
    git(root, "commit", "-qm", "Move file, rename declaration, remove script")
    hints = []
    for flags in [(), ("--diff", base)]:
        findings = scan(root, *flags)
        planted = [i for i in findings if i["path"] == "guidekeeper-qa/AGENTS.md"]
        assert [(i["line"], i["code"]) for i in planted] == [
            (1, "dead-path"), (2, "dead-symbol"), (3, "dead-command")
        ], (flags, name, symbol, findings)
        hint = planted[1]["hint"]
        assert hint in ("", f"did you mean {replacement}?"), (flags, symbol, planted[1])
        hints.append(hint)
        assert [i for i in findings if i not in planted] == ([] if flags else original)
    assert hints[0] == hints[1], (symbol, hints)
    return name, symbol, len(original), hints[0]

def test(row):
    project, sha = row.split()
    try:
        with tempfile.TemporaryDirectory() as tmp:
            result = exercise(Path(tmp), project, sha)
        print("PASS", project, *result, flush=True)
        return result[-1]
    except Exception as error:
        print("FAIL", project, repr(error), flush=True)
        return None

if __name__ == "__main__":
    pins = Path(__file__).with_name("projects.txt").read_text().splitlines()
    with ThreadPoolExecutor(max_workers=3) as pool:
        results = list(pool.map(test, pins))
    passed = sum(hint is not None for hint in results)
    print(f"{passed}/{len(pins)} projects passed")
    print(f"{sum(bool(hint) for hint in results)}/{passed} renames suggested in both scans")
    raise SystemExit(passed != len(pins))
