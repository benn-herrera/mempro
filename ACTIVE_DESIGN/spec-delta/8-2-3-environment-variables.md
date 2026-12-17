# [§8.2.3 Environment variables](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.3-environment-variables.md)

**As it stands:**

```
`MEMPRO_HOME` overrides the store directory (default `~/.mempro`;
```

**Becomes:**

```
`MEMPRO_SERVICE_ADDR` is the loopback `host:port` the memory service listens on and the plugin
calls (default `127.0.0.1:47820`). The plugin reads it from opencode's environment and calls it as
given. The memory service refuses to start on a non-loopback address.

`MEMPRO_HOME` overrides the store directory (default `~/.mempro`;
```

