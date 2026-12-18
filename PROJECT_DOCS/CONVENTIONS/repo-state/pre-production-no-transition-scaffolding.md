### Pre-production: no transition scaffolding

Replacing a mechanism before a release still writes a format migration when a stored format
changes, so existing dev and sim memory stores keep opening.

A SPEC requirement that states the shipping product — such as running under unmodified opencode — is
not a defect while pre-release work departs from it on purpose. Do not report the departure.
