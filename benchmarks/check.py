"""Test Guidekeeper in disposable clones. Never run project code."""
import argparse
import ast
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

args = argparse.ArgumentParser()
args.add_argument("guidekeeper", type=Path)
args.add_argument("--suite", choices=["apps", "tools", "languages"], help="run one suite (default: all)")
args.add_argument("--cache", type=Path, help="optional local clones named owner__project")
opts = args.parse_args()
binary = opts.guidekeeper.resolve()
env = dict(os.environ, GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
           GIT_TERMINAL_PROMPT="0")

# Pinned diagnostics are compared individually. A new finding cannot
# compensate for a real one that disappeared on the same line.
reports = {}
for row in Path(__file__).with_name("reports.txt").read_text().splitlines():
    label, repo, diagnostic = row.split(maxsplit=2)
    assert label in {"confirmed", "unverified", "false", "fixed"}, row
    project_reports = reports.setdefault(repo, {})
    assert diagnostic not in project_reports, row
    project_reports[diagnostic] = label

def verify_reports(project, findings):
    expected = reports.get(project, {})
    seen = set()
    for i in findings:
        diagnostic = f"{i['path']}:{i['line']} {i['code']} {i['message']}"
        assert diagnostic in expected, ("unclassified finding", diagnostic)
        assert expected[diagnostic] != "fixed", ("false alarm returned", diagnostic)
        assert i["severity"] == "error", ("changed severity", diagnostic)
        assert diagnostic not in seen, ("duplicate finding", diagnostic)
        seen.add(diagnostic)
    missing = [d for d, label in expected.items() if label in {"confirmed", "unverified"} and d not in seen]
    assert not missing, ("lost findings", missing)
    return Counter(expected[d] for d in seen)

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
        candidates = [s for s in re.findall(patterns[file.suffix], text, re.M)
                      if s.isascii() and len(s) >= 4 and s != "main" and text.count(s) == 1]
        if not candidates:
            continue
        # Source-looking strings (e.g. Rich's example snippets) aren't declarations.
        if file.suffix == ".py":
            try:
                definitions = {node.name for node in ast.parse(text, filename=name).body
                               if isinstance(node, ast.FunctionDef)}
            except SyntaxError:
                continue
            candidates = [s for s in candidates if s in definitions]
        if candidates:
            return name, candidates[0]
    raise ValueError("no simple declaration found")

def verify_audit(project, findings):
    # Separate cases can share a line. Require a rule and evidence too.
    count = 0
    for row in Path(__file__).with_name("static.txt").read_text().splitlines():
        repo, location, code, evidence = row.split(maxsplit=3)
        if project != repo:
            continue
        name, line = location.rsplit(":", 1)
        assert any(i["path"] == name and i["line"] == int(line) and
                   i["code"] == code and evidence in i["message"]
                   for i in findings), ("missed audit case", row)
        count += 1
    return count

def checkout(root, project, sha, branch):
    git(root, "init", "-q")
    url = "https://github.com/" + project + ".git"
    # Keep GitHub links reproducible even when fetching from a local cache.
    git(root, "config", "remote.origin.url", url)
    if opts.cache:
        url = str((opts.cache / project.replace("/", "__")).resolve())
    git(root, "fetch", "-q", "--depth=1", url, sha)
    git(root, "checkout", "-q", "--detach", sha)
    assert git(root, "rev-parse", "HEAD") == sha
    ref = "refs/remotes/origin/" + branch
    git(root, "update-ref", ref, sha)
    git(root, "symbolic-ref", "refs/remotes/origin/HEAD", ref)

def exercise(root, original):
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
    expected = [(1, "dead-path"), (2, "dead-symbol"), (3, "dead-command")]
    return name, symbol, check_change(root, base, original, expected, name, symbol, replacement)

def check_change(root, base, original, expected, name, symbol, replacement):
    hints = []
    for flags in [(), ("--diff", base)]:
        findings = scan(root, *flags)
        planted = [i for i in findings if i["path"] == "guidekeeper-qa/AGENTS.md"]
        assert [(i["line"], i["code"]) for i in planted] == expected, (flags, planted)
        rename = next(i for i in planted if i["code"] == "dead-symbol")
        assert rename["severity"] == "error" and rename["message"] == f"{symbol} not declared in {name}", rename
        hint = rename["hint"]
        assert hint in ("", f"did you mean {replacement}?"), (flags, rename)
        hints.append(hint)
        assert [i for i in findings if i not in planted] == ([] if flags else original)
    assert hints[0] == hints[1], (replacement, hints)
    return hints[0]

def exercise_language(root, original, symbol, line, name):
    # Only edit the pinned declaration. Other uses in the file must not
    # look like declarations and hide the stale reference.
    file = root / name
    assert file.resolve().is_relative_to(root.resolve()) and not file.is_symlink()
    lines = file.read_bytes().splitlines(keepends=True)
    index = int(line) - 1
    replacement = symbol + "2"
    pattern = rb"\b" + re.escape(symbol.encode()) + rb"\b"
    lines[index], count = re.subn(pattern, replacement.encode(), lines[index], count=1)
    assert count == 1, (name, line, symbol)

    qa = root / "guidekeeper-qa"
    qa.mkdir()
    (qa / "AGENTS.md").write_text(f"`../{name}` defines `{symbol}`.\nRead `../{name}`.\n")
    git(root, "add", "-f", "guidekeeper-qa")
    git(root, "commit", "-qm", "Document declaration")
    base = git(root, "rev-parse", "HEAD")
    before = scan(root)
    assert before == original, ("valid guide", [i for i in before if i not in original])
    file.write_bytes(b"".join(lines))
    hint = check_change(root, base, original, [(1, "dead-symbol")], name, symbol, replacement)
    return name, symbol, hint

def test(row):
    fields = row.split(maxsplit=6)
    if len(fields) == 7:
        fields = fields[1:]  # drop the grammar name
    project, sha, branch, *declaration = fields
    try:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            checkout(root, project, sha, branch)
            original = scan(root)
            matched = verify_audit(project, original)
            counts = verify_reports(project, original)
            run = exercise_language if declaration else exercise
            name, symbol, hint = run(root, original, *declaration)
        lines = [f"PASS {project} {name} {symbol} {hint}".rstrip()]
        for i in original:
            lines.append(f"  {i['path']}:{i['line']} {i['code']}  {i['message']}")
        print("\n".join(lines), flush=True)
        return hint, counts, matched
    except Exception as error:
        print("FAIL", project, repr(error), flush=True)
        return None

def run_suite(suite):
    pins = Path(__file__).with_name(suite + ".txt").read_text().splitlines()
    if suite == "languages":
        tags = Path(__file__).resolve().parents[1] / "grammar.tags"
        selected = {tag.removeprefix("grammar_subset_") for tag in tags.read_text().split()
                    if tag.startswith("grammar_subset_")}
        assert all(len(row.split(maxsplit=6)) == 7 for row in pins), "missing declaration"
        actual = {row.split()[0] for row in pins}
        assert actual == selected, ("grammar mismatch", actual ^ selected)
        assert len({row.split()[1] for row in pins}) == len(pins), "duplicate project"
    print(f"Checking {len(pins)} {suite}", flush=True)
    with ThreadPoolExecutor(max_workers=3) as pool:
        results = list(pool.map(test, pins))
    passed = [result for result in results if result is not None]
    print(f"{len(passed)}/{len(pins)} projects passed")
    print(f"{sum(bool(h) for h, _, _ in passed)}/{len(passed)} renames suggested in both scans")
    counts = sum((c for _, c, _ in passed), Counter())
    print(f"Existing findings: {counts['confirmed']} confirmed, "
          f"{counts['false']} false alarms, {counts['unverified']} unverified")
    if suite == "apps":
        matches = sum(n for _, _, n in passed)
        print(f"{matches}/33 static audit cases matched")
        if matches != 33:
            return False
    return len(passed) == len(pins)

if __name__ == "__main__":
    suites = [opts.suite] if opts.suite else ["tools", "apps", "languages"]
    results = [run_suite(suite) for suite in suites]
    raise SystemExit(not all(results))
