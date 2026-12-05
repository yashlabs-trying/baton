# Dependencies and Pins

## Runtime (Go)

| Module | Version | Why |
|---|---|---|
| `gopkg.in/yaml.v3` | v3.0.1 | strict config/profile parsing |

That is the only module dependency. `modernc.org/sqlite` (and its 11 transitive
modules) was removed in Apex: session state is a bounded in-memory table with an
optional JSONL journal (`sessions.journal_path`).

Everything else is the Go standard library (HTTP, TLS, JSON, crypto, regexp, log/slog).

`go.mod` declares the language version `go 1.24` and pins `toolchain go1.26.11`,
the toolchain used for release archives and the container image. Keeping the
`go 1.24` line keeps Go's 1.24 compatibility defaults (GODEBUG settings); the
newer toolchain brings standard-library security fixes that Go 1.24, no longer
supported upstream, does not receive. The live qualification and the
release-candidate regression runs used go1.24.7; the toolchain update was
re-verified for the release (see `reports/launch/`).

BatonBench, the benchmark chart generator and the example mock upstream use only the
Python standard library.

## Reference sources (research, not runtime dependencies)

| Project | Pin | Use |
|---|---|---|
| vLLM | commit `e3844846` (2026-09-29) | parser/differential + server behavior |
| SGLang | commit `bad4ba9eba` (2026-09-27) | competitive analysis |
| SGLang Model Gateway | vendored in SGLang checkout | cache-aware routing analysis |
| HF transformers | 5.24.1 (Python 3.12, no torch) | template reference |
| llama-cpp-python | 0.3.38 | live CPU backend |
| vLLM (live) | 0.34.0 | live GPU conditions A/B/E/F |
| Qwen2.5-7B-Instruct-AWQ | HF revision used 2026-11-29 | live GPU model (13.4 GB VRAM) |

## Model artifacts

| File | SHA-256 |
|---|---|
| `chat_template.jinja` | `cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f` |
| `tokenizer.json` (not shipped; history archive) | `c0382117ea329cdf097041132f6d735924b697924d6f6fc3945713e96ce87539` |
| `tokenizer_config.json` | `5b5d4f65d0acd3b2d56a35b56d374a36cbc1c8fa5cf3b3febbbfabf22f359583` |
| `config.json` | `18e18afcaccafade98daf13a54092927904649e1dd4eba8299ab717d5d94ff45` |
| GGUF Q4_K_M | `74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db` |

Full manifest: `profiles/models/qwen2.5-0.5b-instruct/MANIFEST.json`.

## Python tooling (optional)

- `transformers` + `tokenizers` for template reference generation
- `regex` for executing the upstream vLLM parser in the differential harness
- `llama-cpp-python` + `llama-cpp-python[server]` dependencies for the live CPU test
- No torch is required for tokenizer/template work.

## Not a dependency

Baton does not import vLLM, SGLang, xgrammar, outlines, tokenizers, NumPy, or PyTorch.
Competitor parsers are executed only by the offline differential harness.

