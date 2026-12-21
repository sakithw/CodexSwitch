# Security policy

## Reporting a vulnerability

Please do not post exploitable vulnerabilities, credentials, tokens, or private user data in public issues. Contact the project maintainer privately through the security contact mechanism on the repository's GitHub page. Include affected version/commit, impact, and reproducible steps where safe. Do not attach real authentication data.

## Current status and boundaries

CodexSwitch manages local profile preferences and starts VS Code. Keep credentials out of all profile fields. Select only trusted installations. Executable and extension metadata checks do not verify signatures.

CodexSwitch leaves sign-in to the official extension. It neither reads authentication files nor queries Credential Manager. It requests keyring storage in new native configs and preserves existing settings. Other processes running as the same Windows user can access shared resources. Environment filtering cannot prevent every credential source or enforce a sandbox. [Account isolation remains unverified](docs/AUTHENTICATION.md).

Diagnostics show personal names and paths locally. Use **Copy safe summary** to share fixed checks only. Avoid screenshots and manual selection of private text. If accounts overlap, stop the test without signing out. Never change global Git identity or environment settings to troubleshoot a profile.

## GitHub and Git

Read the [identity and storage boundaries](docs/GITHUB_INTEGRATION.md) before signing in. GitHub CLI handles its own browser flow and can fall back to plaintext storage if secure storage fails. Git Credential Manager handles GitHub HTTPS transport. Neither a profile preference nor a Git author guarantees the selected remote identity. Never paste credentials into profile fields or repository URLs.

Account status and repository pages are requested explicitly and kept in memory. Portable preferences and backups can include login names, author names and email addresses. Local status and private repository listings can disclose sensitive metadata. Do not share screenshots containing private details.

Use only trusted tools and working trees. Git inspection disables hooks and optional index writes. Clone and worktree destinations must be new directories. Check proposed author changes carefully because linked worktrees can share local configuration. No application workflow pushes, resets or commits.

## Safe handling

Do not commit `.env` files, credentials, session data, local profile directories, logs containing private data, or machine-specific configuration. Report security findings without exposing secrets.

## Phase 8 data handling

Transfer files use an explicit metadata schema. Project locations require a local selection. Treat free text and optional names and paths as sensitive. Local recovery checkpoints include private history and author metadata. Never distribute the Data directory as a sanitized export. See [backup boundaries](docs/BACKUP_RESTORE.md).

Copy diagnostics omits names, folders, environment values and account identifiers. The editor and Codex settings pages can show local paths. Review screenshots before sharing.

## Portable updates

Run the launcher only from a directory controlled by you. Other users or software with write access could replace local binaries or data. The updater checks GitHub anonymously with normal Windows TLS validation and restricts redirect destinations. Release notes and timestamps are informational. A newer stable version must pass [Ed25519 verification](docs/SIGNING.md) against the built-in public key before installation. The first installation needs independent trust in its source. A checksum by itself cannot authenticate a release.

Disable scheduled checks in Settings if needed. Report unexpected verification errors privately and retain the previous executable. Follow the [recovery guide](docs/UPDATES.md). Never share the signing seed, environment dumps or personal application data.
