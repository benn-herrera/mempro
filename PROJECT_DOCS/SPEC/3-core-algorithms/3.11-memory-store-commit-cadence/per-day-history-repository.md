#### Per-day

The day rollover seals the day before the day it runs on into permanent history, at most once (an
empty day is still sealed). When no rollover ran for several days, their content is folded into
that one seal, so permanent history grows by at most one sealed day a day. The seal lands
together with the day's archival ([§3.8](../3.8-cold-storage/index.md)). Integrity checks run once a day: the
sealed day passes thread registry integrity validation, and the rollover leaves derived records fresh.

**Checkpoint.** A mempro **checkpoint** is a commit point taken at a clean service-run stop and after a
project is created. Under the git backend it also commits hand-edits. Creating or closing a thread
lands with its turn. Permanent history is written only at the day rollover, apart from crash recovery
([§4.5.8](../../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)).
