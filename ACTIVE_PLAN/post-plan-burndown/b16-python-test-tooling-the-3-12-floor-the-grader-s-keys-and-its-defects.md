# B16 Python test tooling: the 3.12 floor, the grader's keys, and its defects

- **Fixes:** PR-53, PR-54 (R11-F3, F4 grader half, F6, F7, F9), PR-14 (the grader's half), PR-44
  (R11-F8).
- **Agent:** `devpro:python-coder`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** `tools/test/*.py`, `tools/test/testdata/`; ARCHITECTURE `languages.md`.
- **Work.**
  - S2: 3.12 floor; built-in generics, `X | None`, `collections.abc.Callable`; no
    `from __future__ import annotations`; `encoding="utf-8"` on every open. `languages.md` says so,
    and that the scripts run through runner targets or functions those targets generate.
  - PR-14: `is_composed` keys on the marker file B11 added (the topic-tag directive's first line).
  - R11-F3: the Python tag pattern matches the Go parser's; `TopicTagTest` reads B11's case file.
  - R11-F4, only where the [decision line](decisions-for-the-user-at-approval.md) on new read
    surfaces is accepted: C2 reads `recall.indexed` lines (B15); the active set is read from
    `working-set.json` as ARCHITECTURE then states it. Declined, the two reads stay as they are.
  - R11-F7: `Grader.add` takes everything after `check_id` by keyword.
  - R11-F9: delete `test_record_free_of_the_fact_passes_setup`; the two `RunBuilder` loops call
    `self.build`; loosen the two prose pins to the count and the ids.
- **Facts.** `git grep -n -e 'from typing' -e 'from __future__' -- tools/test` → `staged_session.py:33`,
  `recall_session.py:21`, `capture_relay.py:35`. `sed -n 49,51p tools/test/staged_session.py` →
  `\]\*$`, against `internal/prompt/parser.go:29,45` (`\]\s*\*\s*$`, `[^\]]*`).
- **Test entry.** Changes `TopicTagTest` to read B11's case file in place of its own cases. Changes
  `test_staged_session.py:36` and `test_recall_session.py:112` to build composed messages opening
  with the marker. The R11-F9 cuts above. Unit throughout.
- **Check:** `just py-test` fails on the shared-file tag case `*topic: thr_1 [a] *` before the
  pattern changes.
- **Done-line:** `just py-test` (`python3` → 3.15.3 here), `just test` and `just docs-check-links`
  pass.

