# Next Cycle Backlog

## App-Server Session Mode

Add a long-lived session transport based on `codex app-server` (JSON-RPC), in addition to current `codex exec` mode.

### Scope

- Add a configurable run mode (exec vs app-server)
- Keep current `Run` / `RunStreamed` APIs behavior-compatible
- Support persistent sessions with explicit thread lifecycle
  - start
  - resume
  - fork
  - interrupt
- Add real e2e tests for app-server mode

### Notes

- `codex exec` remains the default mode for backward compatibility
- Avoid forwarding internal env overrides unless explicitly required
