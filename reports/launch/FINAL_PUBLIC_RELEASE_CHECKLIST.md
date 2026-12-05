# Final public release checklist

- [x] Correct clean checkout identified; older local work preserved.
- [x] Local bundle, remote main and candidate branch reconciled.
- [x] Approved release commit verified; report-only evidence descendant verified.
- [x] Four mandatory CI jobs passed, including unmodified Dockerfile build/smoke.
- [x] Main is default; README/documentation publicly reachable.
- [x] Description, eleven topics and benchmark label configured.
- [x] Private vulnerability reporting enabled.
- [x] Annotated tag targets the approved release commit.
- [x] Both release workflow jobs passed.
- [x] Published pre-release contains five platform archives and two verification files.
- [x] Generated archive checksums, manifest and contents verified.
- [x] Linux/AMD64 quick-start checks passed 16/16 under WSL.
- [x] Public Docker pull, architectures, Compose requests and graceful stop passed.
- [x] Experimental features remain disabled; runtime source unchanged.
- [x] Reachable history and archive credential-pattern review completed.
- [x] Named RunPod absent; connected account has no pods.
- [x] Owner-review announcements prepared; no social posts sent.
- [x] Current release independently reproduced: 5/5 archives byte-identical.
- [x] Historical checksum mismatch investigated and disclosed with its limits.
- [x] Owner approved the verified Linux/WSL installation gate; Windows remains unverified.
- [x] Pre-release published; draft=false, prerelease=true; not marked latest.
- [x] Seven assets downloaded anonymously; 5/5 archive checksums; 16/16 public-install smoke checks.
- [x] Release badge displays v0.3.0-rc.1.
- [ ] Social preview uploaded (manual settings step).
- [ ] Mermaid rendering visually confirmed (browser automation unavailable).

Unchecked items are not claimed complete. The absence of native macOS/ARM64
testing and live GPU testing of this final RC remains a documented beta limit.
