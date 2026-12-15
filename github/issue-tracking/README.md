# issue-tracking

Generic CLI for compacting error streams with [Drain](https://github.com/stephen-mcelhose/drain-go) and tracking deduplicated GitHub issues via the `gh` CLI.

## 5-Step Pipeline

1. **Classify from stream** (`classify`) — Streams plain lines or JSONL, trains Drain, collapses repeated failures into fingerprinted clusters (persisted via `--state` / `--save-state`).
2. **Search configured repo** (`search`) —
   - **100% exact match:** `gh issue list --repo <r> --state all --label <prefix>:fingerprint:<id>` (REST Issues API: 5,000 req/hr, zero search-index lag).
   - **Semantic fallback (<100%):** `gh search issues <pattern> --repo <r> --search-type semantic` — flags candidates as `semantic_candidate` for review instead of auto-filing duplicates.
3. **Render issue from template** (`render`) — Generic template builder backed by well-known slots (`summary`, `fingerprint`, `pattern`, `source`, `environment`, `sample`, `count`, `repro`, `expected`, `actual`, `notes`, plus arbitrary `extra` key/value pairs) and optional custom Go `text/template` (`--template`).
4. **File issue** (`track`) — `gh issue create --repo <r> --title <t> --body-file - --label ...` (supports `--dry-run` and `--comment-on-hit`).
5. **Optionally decorate issue** (`decorate` / `project:` in config) — Uses `gh project item-add` + `gh project item-edit --field <Name> --value <Value>` (no raw GraphQL node IDs required). Requires `gh auth refresh -s project`.

## Install

```bash
go install github.com/stephen-mcelhose/ai-tools/github/issue-tracking@latest
```

## Quick Start

```bash
# Preview the full 5-step pipeline without writing to GitHub
cat errors.log | issue-tracking track --config ./example-config.yaml --dry-run

# Persist Drain fingerprints across runs and file/decorate novel clusters
cat errors.log | issue-tracking track \
  --config ./example-config.yaml \
  --state ./drain-state.json --save-state
```
