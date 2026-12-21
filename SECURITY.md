# Security policy

## Reporting a vulnerability

Please do not post exploitable vulnerabilities, credentials, tokens, or private user data in public issues. Contact the project maintainer privately through the security contact mechanism on the repository's GitHub page. Include affected version/commit, impact, and reproducible steps where safe. Do not attach real authentication data.

## Current status and boundaries

CodexSwitch is an early-development project. The current skeleton does not manage profiles, authenticate accounts, or launch VS Code. Do not use it to store credentials.

Planned safeguards include never collecting ChatGPT passwords, never copying raw authentication tokens, omitting authentication state from settings backups, and avoiding automatic changes to global environment variables or Git identity. Separate `CODEX_HOME` directories are not proof of credential isolation; this requires testing against the actual supported Codex authentication behavior.

## Safe handling

Do not commit `.env` files, credentials, session data, local profile directories, logs containing private data, or machine-specific configuration. Report security findings without exposing secrets.
