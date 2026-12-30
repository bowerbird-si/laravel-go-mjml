# Compiler measurements

Run `BENCH=1 bash tools/testdata/comparison/run.sh` from the module root. The optional benchmark also needs Cargo. It times parsing and rendering in one process per implementation. Input loading, compilation of the binaries and process startup are outside the timer. Each result is the median of three batches after one warm-up batch. The system was Linux amd64 on a Ryzen 5 3600 with shared load. Absolute times vary with machine load.

| Input | Implementation | Calls per batch | Mean time per call in median batch | HTML bytes |
| --- | --- | ---: | ---: | ---: |
| Receipt, 221 bytes | Go | 1,000 | 301.49 µs | 5,073 |
| Receipt, 221 bytes | MJML 5.4.1 | 1,000 | 678.48 µs | 5,073 |
| Receipt, 221 bytes | mrml 7.0.0, optimized | 1,000 | 27.95 µs | 3,917 |
| Receipt section repeated 100 times, 14,180 bytes | Go | 10 | 24.34 ms | 289,302 |
| Receipt section repeated 100 times, 14,180 bytes | MJML 5.4.1 | 10 | 31.81 ms | 289,302 |

The receipt contains a heading in the document head, a text block and a linked button. The large input repeats the entire section. The Rust renderer produces a different HTML document. These timings describe these inputs only.
