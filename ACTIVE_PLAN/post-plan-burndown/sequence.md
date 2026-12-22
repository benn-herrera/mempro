# Sequence

- **Two lanes.** The document lane runs B1, then B2 and B3, then B4. The code lane runs B5, B6, B5a,
  B7 through B13, B13a, then B14 through B21, in that order, one at a time: every code item's done-line runs `just test`, which after B18
  runs the Go, plugin and Python suites, so two code items share a build. The code lane starts after
  cold read 1. Up to the concurrent-dispatch cap of 4 (`git grep -n -F 'concurrent dispatches:' --
  '*CONVENTIONS*'` → no output: the default).
- **Shared files.** Two items whose scopes share a file never run at once: an item whose scope
  shares a file with a running item waits for that item to land.
- **Dependencies beyond the order.** B6's store lock lands before B7's open-time rollover. B8 fixes
  PR-05, PR-06 and PR-08 together, from one source of life events. B11 lands before B16 (the grader
  key), B12 before B21 (both edit SPEC §8.2.2), B14, B16 and B17 before B18 (the gate runs their
  suites), B15 before B16, B16 and B17 before B20.
- **Cold reads.** After B1 lands (cold read 1), and after B2 and B3 have landed (cold read 2), the
  session cold-reads SPEC (with THESIS, and alone) and ARCHITECTURE (with THESIS and SPEC), by the
  development skill's `references/project-documents.md` *Cold reads*, through its
  `scripts/cold-read.sh`, with the directory and reader model the
  [decision lines](decisions-for-the-user-at-approval.md) set. Cold read 1 gates every item after B1; cold read 2 gates B4 and B21. A finding
  on text an item changed is fixed by an item the session adds (*Plans*, a later change); a finding
  on text no item changed is settled and dropped.

