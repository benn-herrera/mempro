### Pre-production: no transition scaffolding

A stored format change writes no migration until this document declares the project ready for them; until then
existing dev and sim stores are recreated, and the declaration restarts format numbering at 1.

A SPEC requirement that states the shipping product — such as running under unmodified opencode — is
not a defect while pre-release work departs from it on purpose. Such a departure is recorded by a
"Not built" marker ("Document conventions") on the ARCHITECTURE statement of the shipping
behavior; a departure so marked is not reported.
