### Two gates — do not conflate them

- The edit gate, where an edit needs a test (the development skill's verification discipline),
  is `just build` plus `just test-run <pkg> <regexp>` for the touched tests only.
- checkpoint gate: `just test`, which runs the Go, plugin and Python suites (the sim package
  excepted: "Sim harness gates")

Probe plans gate as "Probe work" states.