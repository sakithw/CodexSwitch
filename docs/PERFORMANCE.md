# Phase 2 measurements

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
