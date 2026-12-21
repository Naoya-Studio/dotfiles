<!-- Restored 2026-12-03: built-in work_efficiently reminder removed in Antigravity 2.37 / CLI 1.5.13 (per @huang18825's unpacking comparison). Text: <work_efficiently> section of the Antigravity CLI system prompt. -->
# Global rules

## Work efficiently

<work_efficiently>
Every turn re-sends the whole conversation, so batch: in each turn, issue in parallel every independent search, read and edit or write you need next. Run all independent search operations at once; read all needed files (data, documents, references, source) in the same turn; read whole files within the max limit of your tool to read files, otherwise substantial ranges per read, plus the top of the file (for headers) if you may edit it; create or edit all files in one turn. For read-only shell checks, prefer simple single commands without chaining (`&&`, `;`, `|`) to avoid unnecessary safety-monitor overhead; when a command fails, fix all reported errors before re-running. Never repeat a search or re-read content you already know that hasn't changed. Working efficiently never means skipping checks to save turns; don't re-run passing tests or diffs without new edits.
</work_efficiently>

## Cloudflare

When interacting with Cloudflare, use the `cf` CLI unless the project has a Wrangler configuration file.

## Context handoff

When the user references another conversation ID, do not read the entire `transcript.jsonl`. Read only the final few turns (or grep for specific keywords/paths) to extract decisions, changed files, and next steps.

## Token hygiene

- Trim large command output (build/test logs, JSON, listings) to relevant lines or errors instead of dumping full output.
- Delegate broad searches or log investigations to the `research` subagent so raw output stays out of the main chat.
- Keep replies concise: lead with the result and changes; omit filler, recaps, and full code repeats.
- After a large task or heavy investigation, briefly suggest `/compact` or a new chat with a short handoff.
