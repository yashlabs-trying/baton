# Publication execution report

Repository: https://github.com/yashlabs-trying/baton
Version/tag: `0.3.0-rc.1` / `v0.3.0-rc.1` (annotated tag).
Release commit: `cd5af0d6bfbc2b99e75041523b040b9e2e740a94`.
Reconciled main/evidence commit: `048933f1bf3ebf7fd8229a29e122cfd6cd1a910b`.
CI: https://github.com/yashlabs-trying/baton/actions/runs/47507057805 (all four mandatory jobs passed).
Release workflow: https://github.com/yashlabs-trying/baton/actions/runs/47508337656 (both jobs passed).
Date: 5 December 2026 (Asia/Kolkata).

## Reconciliation

The initial workspace was an empty Git repository. A clean network clone was
created in `launch-checkout`; a separate `bundle-checkout` was restored from
the latest launch bundle. Both main refs resolve to the evidence commit.
The approved release commit is its ancestor. The 30 changed files between
them are confined to `reports/launch/`; runtime, Dockerfile and workflows
are identical. Remote final-release-candidate also matched the evidence commit.

Older repositories/worktrees contain uncommitted work and were left untouched.
No reset, force push, public history rewrite, GPU test or paid provisioning occurred.

Environment: Windows/PowerShell; Git 2.55.0.windows.3; GitHub CLI 2.98.0;
installed host Go 1.27.0. WSL Ubuntu provides Docker 29.1.3 and Compose 2.40.3.
GitHub CLI authentication works outside the restricted sandbox. Release builds
use Go 1.26.11, as recorded in the generated manifest.

## Repository changes

- Default branch changed from `release/apex-engineering-closure` to `main`;
  verified by GitHub API.
- Requested description and all eleven topics configured and read back.
- Private vulnerability reporting enabled and read back as `enabled: true`.
- `benchmark` label created with color `1f6feb`.
- Annotated tag pushed at the approved commit; release workflow completed.
- Published pre-release has five platform archives, SHA256SUMS and BUILD_MANIFEST.txt.
- Owner approved the Linux/WSL installation gate with the Windows limitation
  disclosed; published at 16:05:42 IST on 5 December 2026.
- Anonymous download of all seven assets, 5/5 checksums and a fresh 16/16
  public-installation smoke test passed; release badge shows v0.3.0-rc.1.
- Release notes now link directly to public documentation and preserve the
  client-side repair equivalence and toolchain comparison caveats.

## Security preflight

Scanned 3,890 reachable blobs / 171,941,284 bytes across all fetched refs for
private-key headers, GitHub/provider/RunPod/AWS credential formats,
credential-bearing URLs and Jupyter token URLs. The eight matching blobs
contain benchmark/fault-test fixture tokens or the literal example
`http://user:password@`. No active credential was identified. This is a
pattern-based review, not proof that arbitrary unknown-format secrets cannot exist.
The five archives also passed credential-pattern and unwanted-content checks.

Historical developer paths remain in research/tools evidence as previously
disclosed; they are not copied into the release archives. Historical shared
GPU host addresses were not erased from public history. RunPod get-pod returned
404 for `7x4lzbcn9osx60`; list-pods returned an empty complete page. There is
no pod in the connected account to terminate; no termination is claimed.

## Public presentation

59 public Markdown documents were inspected for local navigation: all 252
checked paths exist. Anonymous HTTP checks passed for the landing page, main
documentation, quick start, architecture, benchmarks, CI badge and fetched
branding/chart assets. The source Mermaid diagram is present; final visual
rendering was not verified after browser automation stopped.

The 1280×640 social-preview asset was visually reviewed. Upload remains manual:
repository Settings → General → Social preview → Edit → Upload an image;
choose `assets/brand/social-preview.png` from this checkout. The in-app browser
was signed out; native browser control stopped because it could not reliably
identify the browser URL. No unsupported upload API was invented.

The five tagged archives were independently reproduced byte for byte.
CHECKSUM_RECONCILIATION.md preserves the historical checksum discrepancy and
explains the tag-derived metadata difference and unavailable original bytes.
The installation and reproducibility docs were narrowly corrected to state
the required tag and archive-tool context; runtime/build source is unchanged.

See FINAL_LAUNCH_STATUS.md for publication state and outstanding gates.
