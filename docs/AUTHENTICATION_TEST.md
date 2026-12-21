# Manual two-account test

**Status: pending.** This test shows whether two signed-in Codex accounts stay independent. Only a person with two authorized accounts can run it. It takes both accounts, VS Code Stable and the official Codex extension.

## Before you start

- Use the prepared copy at `dist\AuthenticationTest\CodexSwitch.exe`. It contains **Authentication Test A** and **Authentication Test B**, each with its own empty project, and stays open after launching. To prepare your own, create the same two profiles in a fresh folder and turn on **Keep open after launch**.
- Note which account your normal VS Code shows, so you can compare it at the end.
- Leave Settings Sync off and do not install or update extensions during the test.
- Enter credentials only on the official sign-in page. Check which account the browser has selected before you approve.

> **Stop if an unexpected account appears, or if both windows show the same account.** Do not sign out or clear anything. Note the step and what you saw.

## Steps

| Step | Do this | Pass |
| --- | --- | --- |
| 1 | Open **Authentication Test A** and sign in with account A through the Codex sidebar. | A shows account A |
| 2 | Leave A open. Open **Authentication Test B**. | Two separate VS Code windows |
| 3 | Look at Codex in B before you do anything else. | B asks you to sign in |
| 4 | Sign in to B with account B. | B shows account B |
| 5 | Return to A, start a new Codex chat and check the account. | A still shows account A |
| 6 | Close both VS Code windows and CodexSwitch. Start CodexSwitch again and open both profiles. | Both open |
| 7 | Check the account in each window. | A and B are each still signed in to their own account |
| 8 | Open your normal VS Code. | Its account and settings are unchanged |
| 9 | Optional, only if you are happy to sign out of account B: sign out in B, then reopen A. | B is signed out and A is not |

## Report

Send only the step numbers with pass, fail or skipped, your Windows and Codex extension versions, and a short description of any failure. Leave out emails, passwords, tokens, screenshots and file paths.

A session that expired by itself is inconclusive, not a failure. Results apply only to the versions tested.

## Afterwards

The test copy registers its location for your Windows user. The next CodexSwitch you open from another folder will therefore offer it as an existing application. Choose **Run separately** there. Test profile data stays under `%LOCALAPPDATA%\CodexSwitch\Profiles` until you decide to remove it.
