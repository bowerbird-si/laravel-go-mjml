# Compiler measurements

These measurements predate the varied-input comparison and the resulting changes to inheritance, HTML serialization and formatting.

Run `BENCH=1 bash tools/testdata/comparison/run.sh` from the module root. The optional benchmark also needs Cargo. It times parsing and rendering in one process per implementation. Input loading, compilation of the binaries and process startup are outside the timer. Each result is the median of three batches after one warm-up batch. Measured on 30 December 2026 with Go 1.27.5. The system was Linux amd64 on a Ryzen 5 3600 with shared load. Absolute times vary with machine load.

| Input | Implementation | Calls per batch | Mean time per call in median batch | HTML bytes |
| --- | --- | ---: | ---: | ---: |
| Receipt, 221 bytes | Go | 1,000 | 141.10 µs | 5,073 |
| Receipt, 221 bytes | MJML 5.4.1 | 1,000 | 667.29 µs | 5,073 |
| Receipt, 221 bytes | mrml 7.0.0, optimized | 1,000 | 26.13 µs | 3,917 |
| Receipt section repeated 100 times, 14,180 bytes | Go | 10 | 9.41 ms | 289,302 |
| Receipt section repeated 100 times, 14,180 bytes | MJML 5.4.1 | 10 | 46.13 ms | 289,302 |

The receipt contains a heading in the document head, a text block and a linked button. The large input repeats the entire section. The Rust renderer produces a different HTML document. These timings describe these inputs only.

## Raw times

Elapsed microseconds per batch, in execution order. Column one is the discarded warm-up.

| Input and compiler | Warm-up | Run 1 | Run 2 | Run 3 |
| --- | ---: | ---: | ---: | ---: |
| Receipt, Go | 134333 | 141104 | 146204 | 123933 |
| Receipt, MJML | 868653.883 | 781243.868 | 634623.891 | 667290.341 |
| Receipt, mrml | 34324 | 26126 | 25978 | 26155 |
| Large, Go | 152835 | 94094 | 97946 | 73410 |
| Large, MJML | 673841.286 | 475590.762 | 438112.216 | 461345.434 |

## CPU profile

Run `go test -run '^$' -bench BenchmarkLargeReceipt -benchmem -cpuprofile=cpu.out .` and inspect the result with `go tool pprof -top -cum cpu.out`. Before optimization the Outlook pass accounted for 51.46% of CPU samples, including its callees. It scanned the same conditional blocks with several regular expressions. The compiler now locates the boundaries once, handles the common whitespace cases directly and joins rendered siblings once. Font detection scans fragments without making a lower-case copy of the entire body.

The original profile measured 10,523,217 allocated bytes per compile. Three subsequent benchmark batches measured 4,742,086, 4,766,114 and 4,755,652 bytes per compile. The Go benchmark verifies the output length on each iteration. The separate comparison harness checks the bytes.
