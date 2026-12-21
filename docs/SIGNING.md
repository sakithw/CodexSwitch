# Signing portable updates

The development tree ships without a production trust anchor. Signing and installation require a stable build and the reviewed Ed25519 public key. There is no runtime key or server override.

## One-time operator setup

1. On a trusted offline Windows machine, review the source and use an encrypted, access-controlled volume outside the checkout. From the repository root run `go run ./scripts/sign keygen X:\offline\signing.seed` with a new absolute destination. The tool creates a 32-byte random seed stored as 64 hex characters and prints only the public key. Never use fixture keys. Keep two encrypted offline copies under separate access controls and test recovery securely.
2. Independently confirm and record the public value. Set only `PublicKey` in `internal/update/version.go` to the 64 lowercase hex characters. Review the change and distribute the public key through a separate trusted channel before the first download.
3. Configure the protected `release` environment as described in [Releasing](RELEASING.md). Transfer the seed directly from secure storage to its environment secret `CODEXSWITCH_SIGNING_SEED` using a trusted secret manager. Avoid shell arguments, terminal output, clipboard history, repository secrets and logs. Only the signing step needs it.

## File contract and verification

The manifest is the exact UTF-8 output of Go `json.Marshal` on `update.Manifest`. No BOM, spaces or trailing newline. The schema below uses placeholders for the stable tag, decimal byte count and lowercase 64-character digest.

```text
{"application":"CodexSwitch","version":"<tag>","platform":"windows-amd64","filename":"CodexSwitch.exe","size":<bytes>,"sha256":"<hex>"}
```

`update-manifest.json.sig` contains the raw 64-byte Ed25519 signature over those bytes. `CodexSwitch.exe.sig` signs the complete executable directly for standalone verification. `SHA256SUMS.txt` contains the same digest, two ASCII spaces, `CodexSwitch.exe` and LF. Verification requires canonical metadata, matching tag, identity, size, checksums, Windows AMD64 executable format and both signatures. Notes and date are informational.

Using a trusted reviewed checkout of the corresponding stable version and public key, put the five files in a separate directory and run `go run ./scripts/sign verify v1.0.0 X:\review` with the matching tag. Require exit code zero before running the binary. Never trust a verifier or key solely because it accompanied a download.

These signatures authorize CodexSwitch updates. Windows Authenticode publisher verification is separate. SmartScreen warnings remain possible. Any future Authenticode step must precede hashing and Ed25519 signing.

## Rotation

Pause distribution and revoke access to the old secret on suspected compromise. Audit signing runs, notify users independently and generate a fresh key offline. Replace the protected secret and reviewed public constant together. This single-key design requires an independently authenticated manual replacement for existing users when the key changes. Verify the new release out of band and retire old backups according to the incident plan. Never accept a replacement key from release metadata.
