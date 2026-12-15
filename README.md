# ai-tools

Focused, composable CLI tools for agents and developers. Each sub-tool lives in its own directory with its own module/runtime dependencies so tools stay independent and easy to install or extract.

## Tools

| Tool | Path | Description |
| :--- | :--- | :--- |
| Issue Tracking | [`github/issue-tracking`](github/issue-tracking) | Classify error streams with Drain, deduplicate against GitHub issues (exact fingerprint label + semantic fallback), render slot-based templates, file via `gh`, and optionally decorate GitHub Projects v2 fields. |
