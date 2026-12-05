#!/usr/bin/env bash
# Rebuild the golden outputs from the original Python tool.
# Run from the repository root:
#   ORIGINAL=../marlin-config-diff PYTHON=python3 bash golden/regen.sh
# The script writes golden/<case>/<output> files and golden/manifest.tsv.
set -u
ORIGINAL=${ORIGINAL:-../marlin-config-diff}
PYTHON=${PYTHON:-python3}
export PYTHONPATH="$ORIGINAL"
export PYTHONDONTWRITEBYTECODE=1
manifest=golden/manifest.tsv
: > "$manifest"

# record <output file> <args...>: run the original and save stdout and the exit code.
record() {
  out=$1
  shift
  $PYTHON -m marlin_config_diff "$@" | tr -d '\r' > "$out"
  code=${PIPESTATUS[0]}
  printf '%s\t%s\t%s\n' "$out" "$code" "$*" >> "$manifest"
}

for c in clean defects edge rules; do
  d=golden/$c
  if [ "$c" = edge ]; then
    old=$d/old/Configuration.h
    new=$d/new/Configuration.h
  else
    old=$d/old
    new=$d/new
  fi
  record "$d/diff.txt" diff "$old" "$new"
  record "$d/diff.json" diff "$old" "$new" --format json
  record "$d/diff.md" diff "$old" "$new" --format md
  record "$d/diff.csv" diff "$old" "$new" --format csv
  record "$d/diff-all.json" diff "$old" "$new" --show all --format json --fail-on none
  record "$d/risks.txt" risks "$old" "$new"
  record "$d/risks.json" risks "$old" "$new" --format json --fail-on warning
  record "$d/risks.md" risks "$old" "$new" --format md
  record "$d/risks.csv" risks "$old" "$new" --format csv --fail-on info
  record "$d/show-new.txt" show "$new"
  record "$d/show-new.json" show "$new" --format json
  record "$d/show-new-on.csv" show "$new" --enabled-only --format csv
  record "$d/version-new.txt" version "$new"
done
record golden/defects/show-grep.txt show golden/defects/old --grep ^THERMAL_
cat "$manifest"
