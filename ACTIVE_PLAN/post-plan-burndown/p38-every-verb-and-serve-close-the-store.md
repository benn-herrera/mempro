# P38 Every verb and `serve` close the store

- **Lifetime:** shipped. **Rating:** mechanical.
- **Review:** R10.
- **Facts:**
  - The port declares `Close(ctx context.Context) error` (`internal/memops/memops.go:513-515`):
    "Close releases what the adapter holds open on the substrate. Nothing is called on the port
    after it."
  - `git grep -n -E 'ops\.Close\(' -- '*.go' | grep -v _test` →
    `internal/memops/memopstest/contract.go` (`:396`, `:434`, `:609`) and `memopstest.go:85` only.
    No production code calls `Close`.
  - `git grep -n -E 'openHome\(|reconciledOps\(|reconciledOpsWith\(|openStore\(' -- 'cmd/*.go' | grep -v _test | grep -v 'func '`
    returns two kinds of line:
    - the helpers calling one another: `cmd/main.go:81`, `:161`, `:166`;
    - the verbs that open the store: `cmd/archive.go:36` and `:67`, `cmd/index.go:36` and `:58`,
      `cmd/init.go:36`, `cmd/serve.go:47`, `cmd/thread.go:52`, `cmd/verify.go:32`,
      `cmd/version.go:54`.
  - The helpers in `cmd/main.go` return an error after the store is open in three places:
    - `openHome` (`:75`) on `checkHomeFormat` (`:85-88`);
    - `openHome` on `StampHomeFormat` (`:99-102`);
    - `reconciledOpsWith` (`:165`) on `Reconcile`.
  - `serve` returns `errors.Join(serveErr, svc.Stop(context.WithoutCancel(ctx)))` (`cmd/serve.go`,
    the `RunE`'s last line). `memservice.Service.Stop` does not close the store.
- **Scope** (`cmd/`):
  - Each verb listed above closes the store it opened before returning, and joins `Close`'s error
    into the error it returns.
  - `serve` closes after `svc.Stop`.
  - The three error returns in `cmd/main.go` close the store before returning.
- **TEST:** none. Behavior is unchanged, and no SPEC outcome observes the close. The done-line
  confirms that no test breaks.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
