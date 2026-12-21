---
trigger: always_on
description: "Task-based Windows command, search, and web doc routing via fastsh MCP."
---

# fastsh Usage (Windows)
- Use `fastsh` MCP (`call_mcp_tool` with `ServerName: "fastsh"` and `ToolName: "run" | "run_batch" | "session"`) instead of PowerShell (`run_command`) for local code/file searches, log/JSON inspection, multi-step checks, git/build/test runs, and web fetches.
- Batch independent lookups in 1 call with `call_mcp_tool(ServerName="fastsh", ToolName="run_batch")` (`cwd` + `cmds: [...]`), or chain dependent steps via `jobs: [{id, cmd, after: ["prev"]}]` (`$OUT_prev` / `$FILE_prev`).
- Built-ins (0ms spawn, 64 MB cached): `rg --counts -F -e pat1 -e pat2`, `fd -e py . | xargs wc -l | grep -v ' total$' | sort -rn | head -n 5`, `awk`, `jq`, `cut`, `tr`, `outline`, `slice file:a-b`, `diff`.
- Web docs: `fetch <url>` then drill from 1h cache via `--query`, `--find`, `--section`, or `--lines A-B`.
- Keep payloads under context budgets: pass `compact: true` for builds/tests/logs/diffs, set explicit `max_output_bytes` (e.g. `4000`–`8000`) on large reads, and narrow reads with `outline --match`, `slice file:a-b`, or `rg --counts`.
- Background servers/REPLs: `call_mcp_tool(ServerName="fastsh", ToolName="session", Arguments={action:"start", wait_for:"READY"|"port:3000"})`, then `read`, `write`, `kill`.
- If `fastsh` reports `shell parse error` or `unsupported flag`, fall back immediately to the native shell or bypass a shadowed built-in with `FASTSH_NO_BUILTIN=<tool>`.
- Antigravity subagents and `/swarm` workers: enable MCP via `define_subagent(..., EnableMCPTools: true)` or `TypeName: "self"`, and invoke `call_mcp_tool` (`ServerName: "fastsh"`). If a subagent or worker has no MCP tools, run `fastsh run "<cmd>"` (or `& "$env:LOCALAPPDATA\fastsh\fastsh.exe" run "<cmd>"`) instead of writing raw PowerShell.
