### Test-cache hygiene

Go's test cache scopes `just test`; these rules keep it from rerunning packages whose inputs did
not change.

- A generator that rewrites a file tests read leaves identical content untouched.
- A test never creates or removes entries in a directory another package's tests read: run
  memory stores under `test/rundata/` are emptied, never replaced.
- A cache miss is diagnosed with `just test-cache-why <pkg>`, which names the changed input.