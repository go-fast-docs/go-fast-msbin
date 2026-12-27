# Speed and memory

Beside other tools, on 1,000 files of a second set, text alone, with one worker and with 24 ([the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md), 2026-12-26): the 500 `.doc` take 0.27 s and 0.06 s (kreuzberg 0.81 s and 0.14 s), the 300 `.xls` 0.27 s and 0.07 s (calamine 0.31 s and 0.10 s), and the 200 `.ppt` 0.32 s and 0.08 s, where kreuzberg is faster (0.17 s and 0.06 s). Go's garbage collector can be given more memory for less work with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the library and its command keep Go's default, 100. The 2,000 files of both sets of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (738 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.18.0, in gofast v0.16.0, on 2026-12-26):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 1.45 s | 85 MB | 0.25 s | 399 MB |
| 200 | 1.34 s | 134 MB | 0.23 s | 604 MB |
| 400 | 1.25 s | 185 MB | 0.23 s | 882 MB |
