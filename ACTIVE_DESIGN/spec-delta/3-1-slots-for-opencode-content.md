# [§3.1 Slots for opencode content](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.1-working-set-composition/slots-for-opencode-content.md)

**As it stands:**

```
| Tool definitions | The built-in and MCP tool definitions sent with each request. They count against the token ceiling. |
```

**Becomes:**

```
| Tool definitions | The built-in and MCP tool definitions sent with each request. They count against the token ceiling. |

Not built (ROADMAP A6, A7): these three slots. Until they are, opencode's system text and tool
definitions reach the model unchanged and are charged to no slot.
```

