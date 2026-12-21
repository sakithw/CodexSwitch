# Preparing a stable release

The first target is `v1.0.0`. No development build is eligible. These steps require maintainer authorization.

## Repository setup

- Protect `main` with reviews and required Windows CI. Require trusted review of workflow, build, updater and signer changes. Restrict creation, modification and deletion of `v*` tags to release maintainers.
- Create the `release` environment. Allow only protected `main` and protected `v*` tags, require independent reviewers, prevent self-approval and disallow bypass. If these controls are unavailable, defer signing. Provision [the signing key](SIGNING.md) only there.
- Enable the pinned Actions and allow the approved draft job to write repository contents. Keep ordinary CI read-only. Public anonymous delivery requires a public repository and a published stable release. Visibility is a separate owner decision.

## Each release

1. Set `Version` in `internal/update/version.go` to a higher stable `vMAJOR.MINOR.PATCH`. Update documentation and changelog. Ensure configuration remains readable by the previous version. Review the public key and verify each workflow and build dependency.
2. On Windows with Go and MinGW, run `gofmt -l cmd internal scripts` (expect no output), `go vet ./...`, `go test ./...`, `go test -race ./...`, `.\scripts\release.ps1` and `.\scripts\verify-build.ps1`. Review size, icon, metadata, performance, rollback and manual account isolation. CI builds on pushes and pull requests to main and develop. CI artifacts are unsigned development outputs.
3. After approval, merge the reviewed revision into main. Create the exact protected version tag at the main tip. Its push triggers release preparation. For manual preparation, dispatch from main with the same existing tag. Avoid duplicate drafts. Before approving the environment, check the exact commit, source ref, workflow and CI results.
4. The Windows job rechecks refs, tests, builds, checks metadata, signs and independently verifies from disk without the seed. It prepares generated notes and a **draft only** containing `CodexSwitch.exe`, `CodexSwitch.exe.sig`, `SHA256SUMS.txt`, `update-manifest.json` and `update-manifest.json.sig`.
5. Download the draft assets into isolation. [Verify](SIGNING.md) with a trusted checkout, test startup, review notes and confirm the intended tag and five filenames. Publish manually as stable only after explicit approval. Check anonymous discovery and the [permanent download link](https://github.com/sakithw/CodexSwitch/releases/latest/download/CodexSwitch.exe) on a disposable installation. For subsequent versions verify the upgrade from the previous stable build. Fix any defects with a higher version, never by replacing a published asset.

## Local verification

`go test -v ./internal/update` builds disposable Windows launchers with an ephemeral key via Go overlays, checks replacement and failed initialization, and compares fixture metadata. `.\scripts\capture.ps1 -Updates` renders fictional UI states via an isolated overlay under `dist/screenshots/phase10`. Screenshots demonstrate presentation only. Neither mechanism adds a production switch.
