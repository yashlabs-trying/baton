# Final release checklist — Baton 0.3.0-rc.1

**Status: prepared, not published.** Nothing has been pushed, tagged,
released or posted. Every item below marked "publisher" needs your
authorization and is done with the commands at the end.

- Release commit (to tag): `cd5af0d6bfbc2b99e75041523b040b9e2e740a94`
- Evidence commit (branch head, adds `reports/launch/` verification files only): see `git log -1`
- Branch: `feature/final-release-candidate` → to become `main`
- Version: `0.3.0-rc.1` (pre-release, public beta)

## §2 Engineering verification

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Build the unmodified Dockerfile on a normal host | **open — publisher (CI)** | blocked here by a TLS-intercepting proxy; the same file + 2 CA lines builds and passes; CI `docker` job builds the unmodified file ([Docker](DOCKER_VERIFICATION.md)) |
| 2 | Container smoke tests | done | 12/12 quick-start checks, graceful stop exit 0, token absent from logs, Compose up/requests/down |
| 3 | Install, config and quick-start instructions | done | README-only onboarding walkthrough; 16-check smoke on source, archive and container; all examples run ([installation](INSTALLATION_VERIFICATION.md)) |
| 4 | Review and merge the RC into the release branch | prepared — publisher | `main` created locally at the evidence commit; it fast-forwards from the current default branch `release/apex-engineering-closure` |
| 5 | Lab configs out of the public distribution, evidence preserved | done | moved to `research/`; nothing deleted ([repository audit](REPOSITORY_AUDIT.md)) |
| 6 | Binaries and checksums | done | reproducible, `sha256sum -c` OK, govulncheck clean, no leaked paths ([artifacts](ARTIFACT_VERIFICATION.md)) |
| 7 | README, changelog, benchmark docs | done | [documentation audit](DOCUMENTATION_AUDIT.md), [claims audit](CLAIMS_AUDIT.md) |
| 8 | GitHub release v0.3.0-rc.1 | prepared — publisher | tag-triggered workflow creates a **draft** pre-release with archives, `SHA256SUMS`, `BUILD_MANIFEST.txt` and `.github/release-notes/v0.3.0-rc.1.md` |
| 9 | Docker distribution | prepared — publisher | same workflow pushes `ghcr.io/yashlabs-trying/baton:0.3.0-rc.1` (linux/amd64, linux/arm64; no `latest` for pre-releases) |
| 10 | Experimental features off by default | done | tool selection, escape repair, MASI, provider engine, replay off; cache isolation optional and off ([experimental features](../../docs/reference/experimental-features.md)) |

## Mandatory release gates

| Gate | Result |
|---|---|
| Unit, integration, race | pass at `cd5af0d` (go1.26.11) |
| Formatting, vet, module integrity | pass |
| Vulnerabilities | go1.24.13 build: 25 reachable stdlib vulnerabilities → **gate failed**, fixed by moving the toolchain to go1.26.11 → none (source and binaries) |
| Fuzzing | 24/24 targets, no crash |
| Fault matrix / qualification smoke / selector differential | 27/27 · 55/55 · 18,000/18,000 |
| Performance vs previous toolchain (pre-registered thresholds) | 59/60 on the first run (single-client throughput 0.94×, threshold 0.95×); 10-repetition confirmation 0.985× — see [stress and regression](../../docs/benchmarks/stress-and-regression.md) |
| Performance vs the live-qualified commit (code changes) | 60/60 (release-candidate gate, go1.24.7) |
| Reproducible archives | yes |
| Credentials / private data in tree and artifacts | none in the tree or artifacts; one pod address in branch history (see below) |
| Docs: links, commands, claims | 0 broken links; commands executed; all claims allowed and sourced |

## Publisher items before or during publication

- [ ] **Stop or terminate RunPod pod `7x4lzbcn9osx60`** if it is still running
      (cost; its address appears in earlier commits of this branch).
- [ ] Push the branch and let CI run; **all four CI jobs must pass**, in
      particular `docker` (unmodified Dockerfile). If any fails, stop.
- [ ] Make `main` the default branch.
- [ ] Tag `v0.3.0-rc.1` at `cd5af0d`; the release workflow creates the draft
      release and pushes the image.
- [ ] Compare the draft's `SHA256SUMS` with [ARTIFACT_VERIFICATION](ARTIFACT_VERIFICATION.md)
      (tar.gz lines must match; the Windows zip may differ by zlib build).
- [ ] Download one archive from the draft and run the quick start.
- [ ] Make the GHCR package `baton` public (package settings → visibility).
- [ ] Publish the draft release.
- [ ] Repository settings: description, topics, social preview image
      (`assets/brand/social-preview.png`, upload by hand), enable private
      vulnerability reporting, create the `benchmark` label.
- [ ] Optional: add a conduct contact address to `CODE_OF_CONDUCT.md`.
- [ ] Announcements: drafts in [LAUNCH_ANNOUNCEMENTS](LAUNCH_ANNOUNCEMENTS.md);
      post only after the release is public.

## Publication commands

Run from the repository (`/home/claude/yashlabs-trying/baton`, worktree
`/tmp/wt`) with `gh` authenticated for `yashlabs-trying/baton`. Each block
waits for the previous one to succeed.

```bash
# 1. Push the work and create main (fast-forward of the current default branch)
git push origin feature/final-release-candidate
git push origin main                                   # local main = evidence commit
gh repo edit yashlabs-trying/baton --default-branch main

# 2. Wait for CI on main; all jobs must be green (format/vet/tests/race/govulncheck,
#    integration, release-artifacts, docker with the unmodified Dockerfile)
gh run list --branch main --workflow ci --limit 1
gh run watch "$(gh run list --branch main --workflow ci --limit 1 --json databaseId -q '.[0].databaseId')" --exit-status

# 3. Tag the release commit; the release workflow builds a DRAFT release and pushes the image
git tag -a v0.3.0-rc.1 cd5af0d6bfbc2b99e75041523b040b9e2e740a94 -m "Baton 0.3.0-rc.1 (public beta)"
git push origin v0.3.0-rc.1
gh run watch "$(gh run list --workflow release --limit 1 --json databaseId -q '.[0].databaseId')" --exit-status

# 4. Check the draft against the local verification, then try it
gh release download v0.3.0-rc.1 -p SHA256SUMS -O /tmp/SHA256SUMS.release --clobber
diff <(grep tar.gz /tmp/SHA256SUMS.release) <(grep tar.gz reports/launch/raw/artifacts/SHA256SUMS)
docker pull ghcr.io/yashlabs-trying/baton:0.3.0-rc.1 && docker run --rm ghcr.io/yashlabs-trying/baton:0.3.0-rc.1 -version

# 5. Publish (after making the GHCR package public in its settings)
gh release edit v0.3.0-rc.1 --draft=false

# 6. Repository presentation
gh repo edit yashlabs-trying/baton \
  --description "A lightweight, agent-native AI inference gateway built for low overhead, reliable tool calling and efficient AI workloads." \
  --add-topic ai-gateway --add-topic llm --add-topic inference --add-topic ai-agents \
  --add-topic golang --add-topic openai-compatible --add-topic vllm --add-topic tool-calling \
  --add-topic developer-tools --add-topic infrastructure --add-topic high-performance
gh api -X PUT repos/yashlabs-trying/baton/private-vulnerability-reporting
gh label create benchmark --repo yashlabs-trying/baton --color 1f6feb \
  --description "Benchmark reports and reproductions"
```

If step 2 or 3 fails: do not publish. Fix on the branch, re-run the
verification, and move the tag only if it was never published
(`git push --delete origin v0.3.0-rc.1`, delete the draft release).
