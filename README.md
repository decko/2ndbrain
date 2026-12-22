# 2ndbrain

A personal knowledge base CLI. Ingest browser tabs and URLs, extract content, AI-summarize, and browse via a wiki UI — all from a single Go binary.

## Install

### From source

```bash
go install github.com/decko/2ndbrain@latest
```

### Binary download

Download from [Releases](https://github.com/decko/2ndbrain/releases).

## Quick start

```bash
# Initialize a knowledge base in the current directory
2ndbrain init

# Ingest your Firefox tabs (dry run)
2ndbrain ingest tabs

# Ingest and write to inbox
2ndbrain ingest tabs --write

# Ingest a single URL
2ndbrain ingest url https://example.com/article

# Extract content from all ingested URLs
2ndbrain extract all

# AI-enrich with summaries, tags, and key points
2ndbrain enrich all

# Browse your knowledge base in a wiki UI
2ndbrain serve

# Review tag taxonomy health
2ndbrain taxonomy review

# Normalize tags via synonym map
2ndbrain taxonomy apply
```

## Commands

| Command | Description |
|---------|-------------|
| `init [path]` | Initialize a knowledge base |
| `serve` | Start the wiki UI |
| `ingest tabs` | Ingest Firefox tabs |
| `ingest url <url>` | Ingest a single URL |
| `extract <file>` | Extract content from a URL |
| `extract all` | Batch extract all pending files |
| `enrich <file>` | AI-summarize a file |
| `enrich all` | Batch AI-enrich all extracted files |
| `taxonomy review` | Show tag drift report |
| `taxonomy apply` | Normalize tags via synonyms |
| `version` | Print version |

## Configuration

Configuration lives in `.2ndbrain/` (project-local, takes precedence) or `~/.2ndbrain/` (global fallback).

### `.2ndbrain/config.yaml`

```yaml
knowledge_dir: /path/to/knowledge
enrich_model: gpt-4o-mini
enrich_base_url: https://api.openai.com/v1
enrich_api_key_env: OPENAI_API_KEY
# enrich_timeout_seconds: 120
```

### `.2ndbrain/ingestion-rules.yaml`

Rules for tab ingestion: skip hosts, routing rules, auto-tagging.

### `.2ndbrain/taxonomy.yaml`

Tag vocabulary, categories, and synonym mappings.

## Requirements

- **Go 1.21+** for building from source
- **yt-dlp** (optional) for YouTube transcript extraction
- An **OpenAI-compatible API** for AI enrichment (`enrich` command).
  - Config: `enrich_model`, `enrich_base_url` (default `https://api.openai.com/v1`), `enrich_api_key_env` (default `OPENAI_API_KEY`), and optional `enrich_timeout_seconds` (default `120`).
  - Environment variables: `ENRICH_MODEL`, `ENRICH_BASE_URL`, `ENRICH_API_KEY_ENV`, `ENRICH_TIMEOUT_SECONDS`.
  - API keys are read only from the environment variable named by `enrich_api_key_env`; accepted values are `OPENAI_API_KEY`, `$OPENAI_API_KEY`, or `${OPENAI_API_KEY}`. `enrich_api_key_env: none` disables authentication for local endpoints such as Ollama (`http://localhost:11434/v1`). Do not put the key value itself in `config.yaml`.

## License

Apache License 2.0. See [LICENSE](LICENSE).
