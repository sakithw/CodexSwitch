# Localization

English is the default. Use Settings → General → English / සිංහල to switch without restarting. Windows provides font fallback. The launcher uses Unicode Win32 calls and measures Sinhala labels in the available space. Dynamic text such as project paths may use ellipses.

The build embeds `cmd/codexswitch/si.txt`. Each UTF-8 line contains the English lookup key, a vertical bar and its Sinhala translation. Preserve significant spaces and formatting verbs. Write a line break inside a dialog as `\n`. Use `tr` on labels before composing dynamic messages. Use raw text for user names and paths. Keep product names, commands and repository terminology recognizable. No translation service or additional runtime files are required.

The catalog covers the dashboard, settings, common profile, project and GitHub actions, icon tooltips, confirmations, empty states and selected errors. Unmatched strings fall back to English. A test fails when a literal passed to a screen or dialog function has no Sinhala entry. It does not see text assembled from variables, so some compound messages (Git results, page counters, the named item in an export error) and operating system errors remain in English. Native file pickers and message box buttons follow Windows.

Run `go test ./cmd/codexswitch` for catalog validity, key coverage, fallback and Unicode checks. Build the optimized launcher, then run `./scripts/capture.ps1 -Settings` in a fresh PowerShell session. Inspect the Sinhala dashboard and narrow settings window at the current display scale. Additional Windows font configurations and native-speaker review are still useful.
