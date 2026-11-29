# Drawing fast paths

`draw.DrawMask` uses format-aware paths for unmasked `Src` operations into
16-bit pixel buffers: matching-format copies (including overlap-safe copies),
solid `image.Uniform` spans, and `*image.RGBA` sources. Other formats, masks,
and Porter-Duff composition use the standard library path.

Three repeated Go benchmark runs for 400×128 CRGB16 measured:

| Host | Operation | Fast median | `image/draw` median | Speedup |
| --- | --- | ---: | ---: | ---: |
| Raspberry Pi 3 | Same-format blit | 57.4 µs | 15.66 ms | 273× |
| Raspberry Pi 3 | Uniform span | 76.1 µs | 11.99 ms | 158× |
| Raspberry Pi 3 | RGBA source conversion | 6.46 ms | 30.14 ms | 4.7× |
| Apple M2 | Same-format blit | 2.70 µs | 474.9 µs | 176× |
| Apple M2 | Uniform span | 1.89 µs | 617.5 µs | 327× |
| Apple M2 | RGBA source conversion | 187.8 µs | 893.3 µs | 4.8× |
| AMD Ryzen 9 7900 | Same-format blit | 1.57 µs | 400.9 µs | 255× |
| AMD Ryzen 9 7900 | Uniform span | 3.41 µs | 313.4 µs | 92× |
| AMD Ryzen 9 7900 | RGBA source conversion | 159.3 µs | 692.6 µs | 4.3× |
| Intel N100 | Same-format blit | 4.20 µs | 790.3 µs | 188× |
| Intel N100 | Uniform span | 7.39 µs | 638.9 µs | 86× |
| Intel N100 | RGBA source conversion | 341.9 µs | 1.53 ms | 4.5× |

The optimized blit allocates nothing. Uniform spans allocate 4 B in two small
allocations. These measurements cover a 102,400-byte destination and do not
include display refresh or hardware transfer time.

Reproduce on the target host with:

```sh
go test ./draw -run '^$' -bench 'Benchmark(BlitCRGB16|UniformSpanCRGB16|RGBAtoCRGB16)$' -benchmem -benchtime=1s -count=3
```

## Anti-aliased lines

`draw.LineAA(dst, a, b, width, ink)` blends a stroke over a drawing surface.
Supply a premultiplied `color.RGBA` for translucent ink. The RGBA fast path
blends directly into the pixel slice and respects subimage bounds and stride.

## Image blits

`Blit` copies an image into a destination rectangle, applying a tent filter
when the rectangles differ in size. Select a conversion mode per blit:

```go
opts := &draw.BlitOptions{Dither: draw.DitherBlueNoise}
draw.Blit(screen, imageRect, photo, photo.Bounds(), opts)
```

RGB555, RGB565, their BGR variants, Gray2, Gray3Level, Gray4, and both packed
monochrome layouts support `DitherNearest`, `DitherBlueNoise`, and
`DitherFloydSteinberg`. Pass `nil` or a zero-valued `BlitOptions` to use
standard conversion without an additional clip.

Tent resampling of RGBA, NRGBA, and YCbCr sources uses NEON on ARM64 and SSE2
on amd64. NRGBA premultiplication and YCbCr conversion retain 16-bit channels.
It retains just the horizontal rows needed by the vertical filter. Full
renders and clipped redraws use the same filter weights and rounding.

Nearest and blue-noise blits use NEON for packed RGB/BGR and SSE2 or NEON
for Gray4 and packed mono. The scalar path handles partial packed bytes,
remaining pixels and other formats. Build with `-tags purego` to disable
these SIMD paths.

For a partial update, set `opts.Clip` and pass the same full image rectangles.
On integer scrolling, translate `imageRect`, copy the overlapping packed
pixels, and blit the newly exposed area. Nearest and blue noise quantize each
pixel independently. Uncached Floyd–Steinberg replays diffusion from the image
origin through the last affected row.

For repeated Floyd–Steinberg redraws of the same image, keep a cache with the
blit options:

```go
var cache draw.FloydSteinbergCache
opts := &draw.BlitOptions{
    Dither:         draw.DitherFloydSteinberg,
    DiffusionCache: &cache,
}
draw.Blit(screen, imageRect, photo, photo.Bounds(), opts)
opts.Clip = &dirtyRect
draw.Blit(screen, imageRect, photo, photo.Bounds(), opts)
```

The first call renders and stores one packed frame. Later calls can redraw
an arbitrary clip or translate the image without resampling or replaying
diffusion. Call `cache.Reset()` after editing the source pixels in place.
Leave the cache unset for a one-off redraw or a source that changes every frame.

Draw text, menus, and vector overlays with the ordinary drawing functions.
Call the display's refresh method after completing the frame.

Benchmark full frames and eight-pixel-wide redraws with and without scaling:

```sh
go test ./draw -run '^$' -bench '^BenchmarkBlit' -benchmem
```
