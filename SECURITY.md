# Security policy

## Reporting a vulnerability

Please do not post exploitable vulnerabilities, credentials, tokens, or private user data in public issues. Contact the project maintainer privately through the security contact mechanism on the repository's GitHub page. Include affected version/commit, impact, and reproducible steps where safe. Do not attach real authentication data.

## Current status and boundaries

CodexSwitch manages local profile preferences and starts VS Code. Keep credentials out of all profile fields. Select only trusted installations. Executable and extension metadata checks do not verify signatures.

CodexSwitch leaves sign-in to the official extension. It neither reads authentication files nor queries Credential Manager. It requests keyring storage in new native configs and preserves existing settings. Other processes running as the same Windows user can access shared resources. Environment filtering cannot prevent every credential source or enforce a sandbox. [Account isolation remains unverified](docs/AUTHENTICATION.md).

Diagnostics show personal names and paths locally. Use **Copy safe summary** to share fixed checks only. Avoid screenshots and manual selection of private text. If accounts overlap, stop the test without signing out. Never change global Git identity or environment settings to troubleshoot a profile.

## Safe handling

Do not commit `.env` files, credentials, session data, local profile directories, logs containing private data, or machine-specific configuration. Report security findings without exposing secrets.
