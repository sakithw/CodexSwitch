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
