# Manual two-account verification

**Pending.** Use two distinct authorized test accounts, a native Windows VS Code Stable session and the official Codex extension. Keep personal accounts and projects out of the test. Check the normal VS Code environment first so you can compare it afterward. If a shared sign-out could disrupt important sessions, use a disposable Windows user and separate test baseline.

Use the prepared launcher copy in the local `dist/AuthenticationTest-*` folder with its adjacent Data directory. Alternatively, put a fresh launcher in a new writable folder, enable **Keep CodexSwitch open after launch**, create **Isolation Test A** and **Isolation Test B**, and give each its own empty local project. Use this same launcher copy throughout. Each profile prepares its native directories at first launch. Verify different IDs and paths in the local diagnostics. Avoid changing shared extension installations or enabling Settings Sync during testing.

**Stop immediately if an unexpected account appears or both profiles show the same account.** Do not sign out, switch accounts, clear credentials or continue testing. Report the step and symptom only. Never send credentials, emails, screenshots, local paths or raw logs. Enter credentials only in the official interface and check the intended account before accepting a browser prompt.

| Test | Action and pass condition | Result |
| --- | --- | --- |
| A | Open A, choose the Codex icon or run **Codex: Open Codex Sidebar** from Ctrl+Shift+P. Sign in manually and confirm account A privately. | Pending |
| B | Open B alongside A. Check for inherited sign-in before doing anything. With a clean prompt, sign in manually with the second account and confirm B. | Pending |
| C | Return to the still-open A window. Confirm A remains active. | Pending |
| D | Close both test windows completely, reopen both from the launcher and verify each still has its own valid session without a fresh login. | Pending |
| E | Close both test windows and restart the same CodexSwitch copy. Relaunch and check both identities again. | Pending |
| F | Only with explicit approval for this step, sign out of test B using its official UI. Confirm B is signed out and A remains authenticated after reopening. Never sign out of a personal account. Without approval record skipped. | Pending |
| G | Compare normal VS Code with the baseline, including its settings and original sign-in. Leave it unchanged. | Pending |

Record only step letters, pass/fail/skipped, Windows and extension versions, host mode and a sanitized symptom. Treat expired sessions as inconclusive for persistence. A skipped or inconclusive test leaves full verification pending. Results apply only to the tested setup. Removing launcher metadata preserves all session directories.
