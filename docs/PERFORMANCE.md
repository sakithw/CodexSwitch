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
