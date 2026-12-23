"""Check what shipped in a Guidekeeper binary, including unregistered tables."""
import argparse
import json
from pathlib import Path
import subprocess

args = argparse.ArgumentParser()
args.add_argument("binary", type=Path)
opts = args.parse_args()

repo = Path(__file__).resolve().parents[1]
module = "github.com/odvcencio/gotreesitter"
root = Path(subprocess.check_output(
    ["go", "list", "-m", "-f", "{{.Dir}}", module], cwd=repo, text=True
).strip())
licenses = json.loads((root / "licenses/grammars.json").read_text())
approved = {entry["name"] for entry in licenses["entries"] if not entry["copyleft"]}
tags = (repo / "grammar.tags").read_text().split()
prefix = "grammar_subset_"
selected = {tag[len(prefix):] for tag in tags if tag.startswith(prefix)}
if selected - approved:
    raise SystemExit(f"Unapproved grammars: {sorted(selected - approved)}")

# Registry filtering alone can leave disabled tables in the executable.
binary = opts.binary.read_bytes()
embedded = {p.stem for p in (root / "grammars/grammar_blobs").glob("*.bin")
            if p.read_bytes() in binary}
if embedded != selected:
    raise SystemExit(f"Extra tables {sorted(embedded - selected)}, "
                     f"missing tables {sorted(selected - embedded)}")
print(f"{len(embedded)} approved grammar tables in {opts.binary} ({len(binary) / 2**20:.1f} MiB)")
