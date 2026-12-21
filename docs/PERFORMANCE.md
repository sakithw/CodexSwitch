# Phase 11 · first-launch memory

Phase 10 recorded 39.99 MiB of private memory ten seconds after a first launch, against 8.58 MiB on later launches. The cause is now known and fixed.

**Cause.** Go's `crypto/rand` and `crypto/sha256` link a 32 MiB scratch array used only in FIPS mode. CodexSwitch never touched it, so it normally cost nothing. On the first launch of a new executable, something outside the process read the whole program image, and Windows then counted those pages as private to CodexSwitch. The app used no CPU time while about 8,800 pages were loaded. This fits an antivirus scan of an unfamiliar program, but the reader was not identified.

**Fix.** Random profile IDs and update checksums now use the Windows cryptography library, so the array is no longer in the program. `verify-build.ps1` fails if the loaded image grows past 16 MiB. No garbage collection or memory trimming was added.

Private working set in MiB on a first launch, one run each. "Existing" means 100 profiles and 1,000 projects.

| Build | Data | Update check | Start | 5 s | 10 s | 30 s | 60 s | 120 s | Second launch, 10 s |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Before | Fresh | On | 5.59 | 38.28 | 38.28 | 38.28 | 38.21 | 38.34 | 4.95 |
| Before | Fresh | Off | 4.72 | 4.89 | 37.09 | 37.09 | 37.13 | 37.08 | 4.66 |
| Before | Existing | On | 8.62 | 9.28 | 9.28 | 41.27 | 41.23 | 41.09 | 8.37 |
| Before | Existing | Off | 8.52 | 7.90 | 7.90 | 39.90 | 39.93 | 39.88 | 7.84 |
| After | Fresh | On | 5.97 | 6.68 | 6.68 | 6.68 | 6.63 | 6.51 | 4.93 |
| After | Fresh | Off | 4.73 | 5.09 | 5.09 | 5.09 | 5.12 | 5.07 | 4.92 |
| After | Existing | On | 8.40 | 9.09 | 9.09 | 9.09 | 9.02 | 8.91 | 8.32 |
| After | Existing | Off | 8.38 | 8.00 | 8.00 | 8.02 | 8.05 | 8.01 | 7.87 |

The jump happened once, in every combination, with no change in committed memory and no further growth. The Data folder and update checks were not the cause. A completed update check adds roughly 1 MiB.

| Build, 100 profiles and 1,000 projects | Bytes | Loaded image | Warm start | Idle private | Idle CPU, one core | Exit |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Phase 10 | 4,696,576 | 38,584,320 | 202 ms | 8.58 MiB | 0% recorded | 0 |
| Phase 11 | 4,537,856 | 4,870,144 | 200 ms | 7.84 MiB | 0.052% | 0 |

CPU was sampled over 60 seconds and one 15.6 ms scheduler tick is 0.026%, so the two CPU values are not meaningfully different. Total working set averaged 24.2 MiB, including pages shared with other programs. All results come from one Windows 11 PC.

# Phase 10 · portable updater

Windows x64 optimized GUI builds, 100 synthetic profiles and 1,000 projects. Single observations on the same host. CPU measures process time against one core.

| Build | Bytes | Warm dashboard | Idle private working set | Idle CPU |
| --- | ---: | ---: | ---: | ---: |
| Phase 9 baseline | 4,452,352 | 165 ms | 8.32 MiB | 0.02586% |
| v0.10.0-dev manual downloads | 4,696,576 | 202 ms | 8.58 MiB | 0% recorded |

The increase from Phase 9 is 244,224 bytes. No external Go modules were added.

Run `.\scripts\release.ps1` then `.\scripts\benchmark.ps1 -Counts 100 -Projects 1000`. Both starts use isolated local data and disabled checks. First-launch private memory was 41,934,848 bytes (39.99 MiB) after ten seconds, above the 25 MiB target. [Phase 11](#phase-11--first-launch-memory) explains and fixes this.

The warm process stayed responsive over 60.42 seconds and exited with code 0. Its total working set averaged 26,213,983 bytes. The table reports private pages. No CPU increment was recorded during sampling. Short spikes may be below the measurement resolution.

`go test -run '^$' -bench BenchmarkDiscovery -benchmem ./internal/update` measured 7,914 ns, 1,124 allocated bytes and 18 allocations per mocked release lookup. This includes response parsing, validation and comparison. It excludes network setup, storage and UI rendering. Live GitHub timing was outside this test.

# Phase 8 settings and portable management

The optimized AMD64 binary measured 4,412,416 bytes, up 256,000 bytes from Phase 7. No Go modules were added. Each row is one run of `./scripts/benchmark.ps1` (`-Tray` for tray rows, with the window hidden) on one Windows host at 125% scaling. CPU is relative to one core over at least 60 seconds. Memory is in MiB.

| Mode | Profiles | Projects | Warm start | Idle CPU | Private WS | Working set | Threads | Handles | GDI |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Window | 20 | 0 | 148 ms | 0.052% | 4.56 | 20.45 | 8 | 220 | 30 |
| Window | 100 | 0 | 151 ms | 0.052% | 4.90 | 20.83 | 8 | 220 | 30 |
| Window | 1,000 | 0 | 186 ms | 0.026% | 8.58 | 24.84 | 13 | 251 | 30 |
| Window | 100 | 1,000 | 148 ms | 0.026% | 8.21 | 24.37 | 14 | 256 | 30 |
| Tray | 20 | 0 | 137 ms | 0% recorded | 4.84 | 21.43 | 8 | 237 | 28 |
| Tray | 100 | 0 | 142 ms | 0.026% | 4.88 | 21.48 | 8 | 237 | 28 |
| Tray | 1,000 | 0 | 135 ms | 0% recorded | 8.58 | 25.48 | 13 | 268 | 28 |

All runs met the size, startup, private memory and idle CPU targets, and every instance exited with code 0. Total working set, which includes shared pages, reached 25.48 MiB in the largest tray case; the 25 MiB target applies to the private figure. Tray runs end through the native menu's **Exit completely** entry.

`./scripts/capture.ps1 -Stress -Cycles 400` held 39 GDI objects throughout. Handles rose from 221 to 281 by cycle 100, stayed there through cycle 300 and ended at 279. Threads peaked at 18 and ended at 13.

# Phase 7 optional GitHub integration

The optimized AMD64 binary measured 4,156,416 bytes, up 205,312 bytes from Phase 6. No Go modules were added. The same `./scripts/benchmark.ps1 -Counts 100 -Projects 1000` workload produced the following results.

| Build | Warm startup | Idle CPU on one core | Private working set | Working set | Handles | GDI |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Phase 6 repeat | 111 ms | 0.026% | 7.15 MiB | 23.01 MiB | 249 | 29 |
| Phase 7 | 123 ms | 0.052% | 8.19 MiB | 24.13 MiB | 243 | 29 |

The launcher remained responsive over 60.04 seconds with 12 threads and exited with code 0. This run met the size, startup, private memory and idle CPU targets. It measured the local dashboard with no GitHub requests or active Git commands. It excludes external tool memory and does not imply identical results on other machines. Phase 6 recorded variability across runs.

The 100-cycle UI stress test at 125% scaling remained responsive with 36 GDI objects throughout. Handles rose from 218 to 263, with all samples from cycle 50 through 100 at 263. Threads rose from 9 to 14. This short run cannot exclude slower resource growth.

# Phase 6 project library

The optimized Windows AMD64 binary measured 3,951,104 bytes. No module dependencies were added. Two runs of `./scripts/benchmark.ps1 -Counts 100 -Projects 1000` used the same binary, 100 synthetic profiles and 1,000 fictional projects. The timer covers the second launch through profile dashboard population, including catalog loading. The idle measurements cover the launcher dashboard alone.

| Run | Warm startup | Seconds | CPU on one core | Mean private working set | Mean working set | Handles | GDI | Exit |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| First | 139 ms | 60.01 | 1.250% | 8.78 MiB | 25.02 MiB | 256 | 29 | 0 |
| Repeat | 111 ms | 60.00 | 0.026% | 7.15 MiB | 23.01 MiB | 249 | 29 | 0 |

Both instances stayed responsive with 13 threads. The first CPU measurement exceeded the 0.1% target. The repeat met it. The cause of the variation is unknown, so consistent compliance remains unconfirmed.

On an Intel Core i7-13650HX, `go test -run '^$' -bench Library1000 -benchmem -benchtime=2s ./internal/profile` averaged 6.02 ms, 1,045,189 bytes and 4,066 allocations per locked 1,000-project catalog load over 412 iterations. This benchmark excludes rendering, discovery and folder availability checks.

The native UI smoke test exercised folder arguments, adding and pinning, two profile assignments, a preferred profile, a default and removal with files preserved. A separate temporary VS Code window confirmed the preferred launch, workspace and extension-host paths. Attempting the same folder under another profile displayed a warning. Cancelling left only the original launch in history. No account authentication was performed.

# Phase 5 setup and diagnostics

The optimized Windows AMD64 build measured 3,800,576 bytes, up 25,600 bytes from Phase 4. No Go dependencies were added. One run of `./scripts/benchmark.ps1 -Counts 100` measured 147 ms warm startup and 0.026% CPU relative to one core over 60.26 seconds. Mean private working set was 4.05 MiB and mean total working set was 17.65 MiB. The launcher was responsive with 9 threads, 200 handles and 29 GDI objects and exited with code 0. Results exclude VS Code.

At 125% scaling, `./scripts/capture.ps1 -Stress -Cycles 200` sampled 36 GDI objects throughout. Handles rose from 220 to 263 by cycle 50 and reached 272 by cycle 110. Every ten-cycle sample from 110 through 200 stayed at 272 handles and 17 threads, up from 9 threads initially. The window remained responsive. The plateau warrants comparison on longer runs before ruling out slow growth.

# Phase 4 dashboard

The optimized AMD64 build weighs 3,774,976 bytes, an increase of 117,760 bytes (3.22%) over Phase 3. The build includes the nine icon images and adds zero Go module dependencies.

| Profiles | Warm start | Idle seconds | CPU, one core | Mean working set | Sampled peak | Mean private working set | Threads | Handles | GDI |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 20 | 138 ms | 60.05 | 0% recorded | 20,522,487 B | 20,541,440 B | 4,169,173 B | 8 | 219 | 29 |
| 100 | 123 ms | 60.99 | 0% recorded | 20,648,823 B | 20,668,416 B | 4,303,667 B | 8 | 219 | 29 |
| 1,000 | 110 ms | 60.03 | 0% recorded | 24,660,280 B | 24,698,880 B | 8,086,962 B | 13 | 249 | 29 |

Run `./scripts/benchmark.ps1` after the release build. It times a second start until the UI thread reports the expected profile snapshot count. The previous version queried list-box population. The single observations are indicative, not a controlled speed comparison. CPU uses process time relative to elapsed time on one core. Sampling cannot rule out shorter spikes. Each instance was responsive and exited with code 0. An earlier 20-profile run during simultaneous desktop automation registered 0.13% CPU. The table covers the rebuilt binary with desktop automation stopped.

The earlier launcher recorded about 17 MiB mean working set and 3.76–3.77 MiB private for 20–100 profiles. The new dashboard adds drawing resources while keeping the private footprint below the 25 MB goal on this machine.

## UI resource checks

The capture script's stress mode alternates theme selection, editor opening and closing, and resizing. On the final binary GDI stayed at 36 from cycle 0 through cycle 100. Total handles rose from 226 to 264 and threads from 10 to 16. Handles were 263 at all five samples from cycle 50 to 90. The window stayed responsive. The run showed no growth in GDI object counts. The other counters did change and require longer observation before excluding a slow leak. Counts are per launcher process and exclude VS Code.

A separate desktop test repeated filtering, scrolling and switching the favorites filter 12 times on 1,000 fictional profiles. The window stayed responsive and reported 30 GDI objects at the end.

Run capture and benchmark scripts in separate PowerShell processes because each compiles a helper type called Metrics. Test artifacts remain in ignored .cache and dist directories.

# Phase 3 integrated launcher

The optimized Windows AMD64 executable is 3,657,216 bytes, up 2,356,224 bytes from the 1,300,992-byte Phase 2 skeleton.

| Synthetic profiles | Warm start | Idle interval | CPU, one core | Mean working set | Peak sampled | Mean private working set | Threads | Handles | Exit |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 20 | 273 ms | 60.36 s | 0% recorded | 17,868,279 B | 17,887,232 B | 3,939,797 B | 9 | 196 | 0 |
| 100 | 599 ms | 60.31 s | 0% recorded | 17,880,984 B | 17,899,520 B | 3,952,501 B | 8 | 190 | 0 |

Run from the repository root in Windows PowerShell.

```powershell
.\scripts\release.ps1
.\scripts\benchmark.ps1
```

The harness makes isolated copies under .cache and seeds fictional profiles. It opens and closes each dataset once before timing its second startup through list population. It samples the launcher once a second, excluding external processes. Private working set counts resident pages without the shared bit via QueryWorkingSet. A negative value means unavailable. CPU is process CPU time divided by elapsed time. No CPU increment was measurable at this resolution. Threads and handles are end samples. Both windows responded and closed normally. Screenshots go to dist. These are single warm runs on one machine. Results may vary by disk, machine load and installation layout.

## Phase 2 measurements

Windows amd64, Go 1.27.5, Intel Core i7-13650HX. One local run using temporary folders and synthetic profiles. Disk latency will vary, particularly on removable media.

```powershell
go test -run '^$' -bench . -benchmem -benchtime=1s ./internal/profile
```

| Operation | ns/op | Bytes allocated/op | Allocations/op |
| --- | ---: | ---: | ---: |
| Load 100 | 1,701,082 | 173,475 | 303 |
| Load 1,000 | 8,322,603 | 1,807,724 | 3,119 |
| Search 1,000 in memory | 249,278 | 23,888 | 1,005 |
| Toggle one favorite among 100 | 30,656,408 | 237,252 | 668 |

Load includes locking, settings, decoding and validation. Save includes rereading, validation, backup and flushed replacement. Searches use an existing snapshot. Setup uses batch creation outside the timed loops. Single edits rewrite the catalog, so measure larger saves before adding frequent autosave.

The optimized GUI binary measured 1,300,992 bytes, a change of 0 bytes from Phase 1. The command does not import the profile engine yet. Measure again after integration. The window opened, responded and closed normally. Warm startup, idle private working set and 60-second CPU usage remain unmeasured.
