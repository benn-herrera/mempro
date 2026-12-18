# [Pinned release](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/pinned-release.md)

The leaf is removed.

For the plan: CONVENTIONS `house-rules-for-agents/opencode-clone-referent-only.md` cites this
leaf ("it moves only in the change that states the supported release (ARCHITECTURE "Pinned
release")"). Its replacement: "The opencode source clone at `../opencode` is read-only. Never edit
it. It stays on the tag of the opencode release the host side follows, and moves only in the change
that moves the host side to another release (SPEC §1.9)." ROADMAP A12a cites this leaf and says
"pin that release as the supported one". The plan changes it to "move the host side onto it (SPEC
§1.9). (ARCHITECTURE "Model access and inference telemetry".)"

