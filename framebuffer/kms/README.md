# KMS display backend

The `framebuffer/kms` package provides a DRM/KMS display backend on Linux and FreeBSD 15.1 amd64 with a compatible drm-kmod driver. It supports connector and mode selection, double-buffered scanout, and vblank-synchronized page flips. Refresh queues each page flip and waits for the previous flip before reusing its buffer, allowing callers to draw the next frame while the current flip is pending. Its pixel conversion path prepares the library's image formats for the display's scanout buffer using optimized CPU code.

## Pixel conversion performance

Single-goroutine Go benchmarks for RGBA-to-XRGB8888 conversion at 400×1280:

| Test system | Optimized path | Scalar path | Gain |
| --- | ---: | ---: | ---: |
| Raspberry Pi 3 | 2.318 ms | 19.202 ms | 8.3× |
| Apple M2 | 56.6 µs | 841.9 µs | 14.9× |
| AMD Ryzen 9 7900 | 58.6 µs | 704.1 µs | 12.0× |
| Intel N100 | 125.8 µs | 1.516 ms | 12.0× |

The KMS demonstration also sustained about 51 FPS on a Raspberry Pi 3 at 400×1280 with a 60 FPS target. This end-to-end measurement includes rendering, scanout conversion, and synchronized page flips.

## Rotated scanout

`Display.SetRotation` supports 90°, 180°, and 270° clockwise orientations.
Quarter turns swap the logical width and height. The current KMS backend rotates
the CPU shadow image into the native scanout buffer during `Refresh`; it does
not use a DRM plane rotation property.

RGBA-to-XRGB8888 benchmarks at 800×480, with three 2-second subtest samples
on a Raspberry Pi 3 (ARMv8, Go ARM64) before the 90° kernel update:

| Rotation | Optimized ARM64 path | Scalar Go reference | Speedup |
| --- | ---: | ---: | ---: |
| 90° | 1.65 ms | 24.34 ms | 14.8× |
| 180° | 1.59 ms | 9.08 ms | 5.7× |
| 270° | 1.64 ms | 25.56 ms | 15.6× |

The no-rotation conversion measured 1.21 ms on the same Pi 3.

On a Raspberry Pi 4, the arm64 90° kernel transposes four 4×4 tiles in
registers and writes 64 contiguous bytes to each of four destination rows. It
revisits the same 16 source rows as it advances through a worker’s scanout
rows. A final partial strip uses 16-byte stores for the remaining 4×4 tiles.

At 1280×400 with four workers, rotating an RGBA image into alternating private
DRM dumb buffers on the Pi 4 gave these medians. Each revision ran five
interleaved one-second samples alongside a 25 FPS background-rendering
workload. CPU time sums user and system time across the benchmark process.

| Destination and metric | v1.4.2 | v1.4.3 |
| --- | ---: | ---: |
| DRM mapping, elapsed time per frame | 3.591 ms | 1.719 ms |
| DRM mapping, CPU time per frame | 7.960 ms | 3.540 ms |
| Go heap, elapsed time per frame | 0.839 ms | 0.836 ms |

To measure conversion on a DRM mapping, set the card path for your system.
The benchmark creates two private buffers and does not queue a page flip.

```sh
DISPLAY_BENCH_DRM_CARD=/dev/dri/card1 go test ./framebuffer/kms -run '^$' \
  -bench '^BenchmarkMappedRotation90$' -cpu=4 -benchtime=1s -count=5
```

The 270° arm64 kernel uses 4×4 tiles, and the 180° kernel mirrors four pixels
per vector. Independent row bands run in parallel. The amd64 path uses fused SSE2 4×4
transpose tiles for quarter turns and a SIMD mirror for 180°. Both have a
portable Go fallback for dimensions that do not fit their tile. On the Pi 3,
the rotated conversion paths allocate 448 B (7 allocations) per frame.

If the producer already supplies packed XRGB8888, it can skip the initial
RGBA-to-XRGB conversion. On the Pi 3, the packed-XRGB benchmark measured
1.73 ms at 90°, 1.41 ms at 180°, and 1.73 ms at 270°.
Reproduce with `go test ./internal/buffer -run '^$' -bench
'^BenchmarkCopyToXRGBRotation$' -benchmem -benchtime=2s -count=3`.

Before the 90° kernel update, the 800×480 RGBA benchmark on an Apple M2 measured 38.2 µs at 0°,
31.9 µs at 90°, 44.3 µs at 180°, and 31.6 µs at 270°. On an Intel N100 it
measured 77.3 µs at 0°, 66.4 µs at 90°, 62.6 µs at 180°, and 67.3 µs at 270°.
The Apple M2 results use two to three 2-second samples; the Intel N100 results
are one 1-second sample on `cida.maze.network`. These results use NEON on Apple
Silicon and SSE2 on amd64. The amd64 kernel currently uses 4×4 tiles; libyuv's
current AVX2 implementation uses larger 8×8
tiles ([source](https://chromium.googlesource.com/libyuv/libyuv/+/refs/heads/main/source/rotate_argb.cc)),
which remains a candidate for further porting and measurement.

Full-resolution end-to-end measurements on the Raspberry Pi rig, using its
preferred 400×1280 KMS mode, an unchanged 60 FPS request and unscaled rotozoom
test, with the triple-buffered KMS path (8 seconds per run):

| Orientation | Frames in 8 s | FPS | Draw average | Refresh average |
| --- | ---: | ---: | ---: | ---: |
| 0° | 406 | 50.7 | 15.1 ms | 3.2 ms |
| 90° | 354 | 44.2 | 14.9 ms | 7.6 ms |
| 180° | 404 | 50.5 | 15.1 ms | 3.7 ms |
| 270° | 356 | 44.4 | 14.7 ms | 7.8 ms |

The 90° and 270° runs reached 87.2% and 87.6% of the no-rotation FPS; 180°
reached 99.6%. Quarter turns are close to, but still below, the 90–95% target.
The rig exposes no 90°/270° fbdev rotation, and its KMS plane
advertises only 0°/180° rotation; this backend currently uses software
rotation. The KMS backend uses legacy modesetting/page flips and does not yet
set DRM plane rotation properties, so the rig cannot take a kernel 90° path.

## Packed XRGB render targets

KMS can supply a software render target through `NewRenderTarget`. The demo
uses the same drawing operations on the packed XRGB8888 target and its RGBA
fallback. `PresentFrame` copies or rotates the target into a free scanout
buffer. The renderer can reuse its software target as soon as the call returns.

The following measurements are from a Raspberry Pi 4 Model B Rev 1.5 running
Linux ARM64 and Go 1.27.3. The HDMI output used its native 400×1280 mode with
a 60 FPS request and the unchanged, unscaled chart and rotozoom. The display
sidecar was stopped for the measurements and resumed afterward. The values are
medians of three interleaved eight-second runs per format and orientation.

| Target | Rotation | FPS | Relative to 0° | Draw (ms) | Scanout preparation (ms) | Page-flip wait and queue (ms) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| XRGB | 0° | 58.64 | 100.0% | 7.5 | 1.24 | 8.15 |
| XRGB | 90° | 57.70 | 98.4% | 7.6 | 1.65 | 7.98 |
| XRGB | 180° | 57.77 | 98.5% | 7.6 | 1.57 | 8.06 |
| XRGB | 270° | 55.90 | 95.3% | 6.7 | 4.91 | 6.14 |
| RGBA | 0° | 58.02 | 100.0% | 7.4 | 1.79 | 7.91 |
| RGBA | 90° | 57.65 | 99.4% | 7.5 | 1.68 | 8.01 |
| RGBA | 180° | 57.77 | 99.6% | 7.5 | 1.57 | 8.07 |
| RGBA | 270° | 55.92 | 96.4% | 6.7 | 4.98 | 6.04 |

The paired 90° packed runs reached 98.3–98.6% of the corresponding 0° runs.
The original demo on this Pi measured 59.5 FPS at 0° and 59.4 FPS at 90° in
one run per orientation before the render-target change. After rebasing past
PRs #36 and #37, a packed XRGB confirmation run measured 58.28 FPS at 0°
and 57.65 FPS at 90° (98.9%). The merged pixel fill routines are outside the
draw and scanout paths measured here.

The scanout-only benchmark uses 400×1280 heap buffers. It includes the copy
or transpose and any format conversion. The five-sample medians are below.

| Rotation | RGBA (ms) | Packed XRGB (ms) |
| --- | ---: | ---: |
| 0° | 1.86 | 0.91 |
| 90° | 1.37 | 1.33 |
| 180° | 1.10 | 1.07 |
| 270° | 3.56 | 3.09 |

Run the demo on the connected DRM card and change `-rotation` to compare the
orientations. Add `-rgba` for the RGBA control with the same timings.

```sh
go run ./cmd/display-test-framebuffer -backend kms -kms-device /dev/dri/card1 \
  -connector HDMI-A-1 -width 400 -height 1280 -rotation 90 -fps 60 -duration 8s

go test ./internal/buffer -run '^$' -bench '^BenchmarkScanout400x1280$' \
  -benchmem -benchtime=400ms -count=5
```
