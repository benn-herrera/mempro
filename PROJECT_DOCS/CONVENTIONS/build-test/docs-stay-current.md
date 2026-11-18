### Docs stay current

ROADMAP.md is updated when an item ships or is superseded; a known defect is a ROADMAP item,
removed by the change that fixes it.

- **Shape.** A category is a `##` heading and every item is a `###` ticket inside one. A bold
  or bullet item never stands at category level. `just roadmap-check` fails on that, and on any
  item checked off with `[x]`.

