# Contributing

Thanks for helping with CodexSwitch. The app is early-stage; check [ROADMAP.md](ROADMAP.md) and open an issue before starting large or security-sensitive changes.

## Development

- Use current stable Go on Windows x64.
- Keep dependencies small and prefer the standard library.
- Keep the Windows UI native and event-driven; do not add a browser runtime or backend service.
- Never commit credentials, tokens, Codex session data, local profile data, or user-specific VS Code data.
- Do not claim planned functionality works until it is implemented and verified.

Run `scripts/build.ps1` to build the development executable. Describe any checks you ran and their actual results in your pull request.

## Changes and pull requests

- Use conventional commit messages such as `feat: add profile validation` or `docs: clarify portable storage`.
- Keep changes focused, explain user-visible behavior, and link related issues.
- Call out security, compatibility, and performance impact. Include manual test steps for UI changes.
- Do not include secrets in screenshots, logs, or issue attachments.

The developer handles GitHub authentication and pushing. Never force push or publish a release without explicit approval.
