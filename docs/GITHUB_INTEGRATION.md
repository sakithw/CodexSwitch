# GitHub and Git workflows

CodexSwitch works offline for profile and project management. Git and GitHub CLI are optional and installed separately. Startup checks for tool files. Opening **GitHub** shows the current local preferences without contacting GitHub.

## Which identity matters?

| Identity | Source | Effect |
| --- | --- | --- |
| Preferred login | Portable profile metadata | Local association and mismatch warning |
| Authenticated CLI account | Latest successful manual check for github.com | The active CLI login supplies API access |
| Git commit author | Repository-local configuration and effective Git author | Attribution on future commits |
| VS Code GitHub session | VS Code Accounts menu | Editor extensions and features |
| Git transport | Git Credential Manager for CodexSwitch HTTPS operations | Remote clone and fetch access |

Separate VS Code user-data directories cannot guarantee independent Git credentials. [Git Credential Manager's multiple-user guide](https://github.com/git-ecosystem/git-credential-manager/blob/main/docs/multiple-users.md) explains account selection and user hints. Configured helpers, the selected remote and organization policy can all matter. No profile launch changes the active GitHub CLI account or the Windows credential store. Verify the intended account in each tool. Independent simultaneous GitHub authentication remains unverified.

## Connect and select

1. Install a trusted current [GitHub CLI](https://cli.github.com/) for account checks and repository browsing. Refresh dependencies in Settings after installing tools.
2. Choose **GitHub → Refresh status** to check configured accounts with [gh auth status](https://cli.github.com/manual/gh_auth_status). This requires a CLI with JSON, jq and `--no-refresh` support. CodexSwitch accepts only successful records and displays the active login and last check. A failed or expired account may require manual reauthentication. An unavailable check gives no evidence about editor sessions.
3. For an additional account, **Connect account** opens the [official CLI browser flow](https://cli.github.com/manual/gh_auth_login) after confirmation. Enter codes and credentials only in the official console and browser. Verify the browser account. Decline Git setup. The process receives a temporary global Git configuration path. The CLI can change its active login and host protocol. It can also fall back to plaintext storage if its secure store fails. Use this flow only with working OS credential storage. Return to CodexSwitch and refresh after completion.
4. In **Accounts**, choose a verified login, a profile and confirm. Alternatively use **Profile preferences** to enter an unverified local preference and optional author fields offline. **Clear association → Save preferences** leaves external logins intact. Preferences are also accessible from **Edit profile**.

## Browse and clone

**Browse repositories** asks before displaying potentially private results for the active CLI account. A mismatch with the profile preference is highlighted. If the account is wrong, cancel and select the appropriate account independently in the official CLI before refreshing. There is no automatic account switching.

The browser uses [gh api](https://cli.github.com/manual/gh_api) and the [authenticated repository endpoint](https://docs.github.com/en/rest/repos/repos#list-repositories-for-the-authenticated-user) for owned, collaborator and organization repositories. Ten results are requested per page, ordered by update time. Search matches names and descriptions on the current page and remains active across pages. Cycle the visibility filter for all, private or public. Select a row for its description preview, visibility, branch, date and browser or clone actions.

The active login is checked before and after each page. A detected change discards the result. These checks cannot lock an external session. Cancel stops pagination and ignores a pending API response. An in-flight CLI request can finish independently to avoid interrupting credential rotation. Wait after a rate-limit notice. For missing private repositories, check the active account, repository permissions and organization SSO authorization.

**Clone by URL** also works without the CLI. Paste a clean `https://github.com/owner/repository` URL with an optional `.git` suffix. Choose a parent or type a new local directory. Choose a preferred profile or **No preferred profile**. Review the URL and destination before confirming. Existing directories, including empty ones, are refused. Progress shows only recognized stages and percentages. Cancellation requests termination of the Git process and its Windows job when available. Inspect any partial directory manually. CodexSwitch never deletes it.

A successful clone or worktree is added to Projects. Select **Open VS Code** from the resulting project menu. If a library write fails, the files remain available for manual import. Nothing opens automatically.

## Local repository actions

Open **Projects → … → Git repository** for a trusted working-tree root. Install [Git for Windows](https://gitforwindows.org/) for these operations. **Refresh status** or F5 reads local Git data. **View changes** lists staged, unstaged and untracked paths using [porcelain status](https://git-scm.com/docs/git-status). It omits submodule state and file contents. Ahead and behind counts use existing upstream refs and can be stale. The last commit is shown as an abbreviated ID and date. Safe GitHub origins, including standard SSH shorthand, are displayed as HTTPS. Other origins are hidden.

- Choose a profile and **Apply local author** to preview and confirm both author fields. [Local Git configuration](https://git-scm.com/docs/git-config) can affect other profiles and linked worktrees. Editing an author never selects transport credentials. Effective values reflect this tool's sanitized process environment and can differ from a terminal with overrides.
- **Fetch origin** requires explicit confirmation and a validated HTTPS GitHub origin. It updates remote-tracking refs and FETCH_HEAD without merging, pruning or pushing. Clone and fetch use the installed Git Credential Manager. To limit URL rewrites and inherited helpers they bypass system and global Git configuration for those commands. Custom corporate proxies, certificates, credential helpers or redirects may require using Git independently.
- **Create worktree** requires a new branch and a new local directory outside the original folder. Review both before creating a [linked worktree](https://git-scm.com/docs/git-worktree) at HEAD. Use a repository with a commit. Worktrees share repository objects and configuration.
- **Open VS Code** uses the selected profile. Press [Ctrl+Shift+G](https://code.visualstudio.com/docs/sourcecontrol/overview) in that window to display Source Control. CodexSwitch does not inject keystrokes.

Git commands disable hooks, filesystem monitors, automatic submodule operations and lazy object fetching. Custom clean and smudge drivers can prevent inspection. Git LFS filters are disabled for these commands, so LFS files can appear as pointers. Use trusted installations and repositories. These restrictions do not make Git a sandbox.

## Verification boundary

Local tests used Git for Windows 2.53.0.windows.2 with disposable repositories. GitHub CLI 2.108.0 and Git Credential Manager 2.7.3 were identified through help or version queries. Tests used simulated API responses, transport failures and a controlled child for cancellation. No real account, remote clone, network fetch or private repository access was tested. Screenshots from `./scripts/capture.ps1 -GitHub` show unchecked account state and a fictional local fixture.
