# Golden files

Every expected output in this folder was made by running the original Python tool `marlin-config-diff`
on the input headers in this folder. No expected value was written by hand.

| Case | Inputs | What it covers |
|---|---|---|
| `clean` | `clean/old` (stock) and `clean/new` (printer-a), directory mode | safe edits: info findings only, exit 0 |
| `defects` | `defects/old` (stock) and `defects/new` (printer-b), directory mode | planted risks, a moved define, a CRLF file, exit 1 |
| `edge` | `edge/old/Configuration.h` (stock) and `edge/new/Configuration.h` (broken), file mode | PARSE001 and PARSE002, duplicate keys, an open `#if` |
| `rules` | `rules/old` and `rules/new`, directory mode | most rule IDs, RISK099, hex and float values, `#undef`, `#elifdef`, moves, a Latin-1 byte |

The `clean`, `defects`, and `edge` inputs are copies of the synthetic samples of the original. The `rules`
inputs were written for this port; their outputs still come from the original.

`manifest.tsv` lists one row per output file: the file, the exit code of the original, and the arguments.
The Go tests run each row and compare the output and the exit code.

To rebuild the files, check out the original next to this repository and run from the repository root:

```
ORIGINAL=../marlin-config-diff PYTHON=python3 bash golden/regen.sh
```

All data is synthetic.
