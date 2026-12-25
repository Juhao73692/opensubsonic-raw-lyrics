# RawLyrics for OpenSubsonic

RawLyrics lets a player list the original lyrics files for a song, choose an
edition, and download it byte for byte.

**Community proposal** · Extension `rawLyrics` · Version `1`

[Specification](SPEC-v1.md) · [Go client](examples/client/main.go) · [Go server](examples/server/main.go)

## Why RawLyrics?

Lyrics formats evolve independently of the API. By reading TTML, Enhanced LRC,
or ASS directly, players can use features such as word-level timing, separate
vocal parts, pronunciation guides, and styling. They can support new markup
as soon as their parsers understand it, without waiting for changes to the
server or the OpenSubsonic schema.

- **Preserve the original bytes.** The server streams the file without
  transcoding it, stripping a byte order mark, changing line endings, or
  wrapping it in JSON or XML.
- **Choose an exact edition.** Each distinct file currently registered on
  the server has a unique `lyricsId`. Files remain separate even when their
  format, language, or digest matches. Reordering the list leaves IDs intact.
- **Transfer only what the player needs.** The player lists metadata first
  and downloads only the selected file. The server can skip parsing lyrics
  and serializing every line of every edition on each request.

RawLyrics is optional and leaves existing endpoints unchanged. Players that
prefer structured lyrics can keep using [`songLyrics`, including v2](https://opensubsonic.github.io/docs/extensions/songlyrics/).
Players that already parse files from other lyrics providers can reuse their
parsers and renderers. Servers can support either extension or both.

## How it works

Check the public [`getOpenSubsonicExtensions`](https://opensubsonic.github.io/docs/endpoints/getopensubsonicextensions/)
response for `rawLyrics` with `1` in its `versions` array. If there is no common
version, keep using the player's existing lyrics path. Version 1 adds two
authenticated endpoints. The examples omit common request parameters.

| Request | Successful result |
| --- | --- |
| [`getRawLyricsList?id=42&f=json`](SPEC-v1.md#3-listing-lyrics-files) | One entry per visible file in `rawLyricsList.lyricsFiles`, or an empty array |
| [`getRawLyricsFile?id=42&lyricsId=r2`](SPEC-v1.md#5-retrieving-a-lyrics-file) | The selected file's original bytes |

Each [file descriptor](SPEC-v1.md#4-lyrics-file-descriptors) requires only
`lyricsId`, `format`, and `size` in bytes. Servers may also provide `hash`,
`mediaType`, `charset`, `primaryLang`, `langs`, `label`, `priority`, and `custom`.
Players can use `size` to skip oversized files before downloading them. The
optional `charset` hint can help decode older files that use encodings other
than UTF-8. An omitted hint leaves the encoding unknown.

## Implementation notes

**Server integration.** A server can use its existing file index, authentication,
and response envelope. It need not detect the character encoding or convert
between formats. RawLyrics reuses OpenSubsonic [error codes](SPEC-v1.md#6-errors)
`0`, `10`, `50`, and `70`. Like [`download`](https://opensubsonic.github.io/docs/endpoints/download/),
the file endpoint returns errors as `text/xml`, even for `f=json`. Clients
accept new file bytes only with HTTP 200 and `application/octet-stream`.

**Access control.** On every download, [check song access first](SPEC-v1.md#51-request-processing),
then verify that the exact `lyricsId` appears in the caller's current list
for that song. Only then may the server send bytes or return HTTP 304.
This also applies to files shared across songs. For denied access, return
`50` or `70` independently of the requested file ID. A query scoped to the
caller's libraries can return `70` for both hidden and missing songs without
a separate privileged lookup.

**Caching and compression.** When the current list includes a SHA-256 `hash`,
a player can [reuse cached bytes](SPEC-v1.md#7-content-changes-and-caching)
with the same `lyricsId` and `hash`, skipping the file request. Without a
digest, `ETag` and `If-None-Match` allow a `304 Not Modified` response with
no body. Standard HTTP compression such as gzip or Brotli can reduce transfer
size. The listed size and digest always describe the original bytes after
HTTP decoding.

## Try it locally

Use Go 1.22 or later. Both examples use only the standard library. Run all
commands from the repository root.

Start the server in one terminal. It listens on `127.0.0.1:4533` until you
press Ctrl+C.

```sh
go run ./examples/server
```

In a second terminal, download the preferred TTML edition and compare it
with the [original file](examples/opaque.ttml).

```sh
go run ./examples/client > received.ttml
cmp examples/opaque.ttml received.ttml
```

The client reports `Selected "r2" (ttml, 290 bytes)` on stderr and writes the
file to stdout. A successful `cmp` prints nothing. The UTF-8 BOM, CRLF line
endings, comment, spaces, and `demo:mark="001"` attribute all survive.

Try a different selection or inspect the list directly.

```sh
go run ./examples/client -lyrics-id r1 > received.alt.ttml
go run ./examples/client -format lrc > received.lrc
curl -sS 'http://127.0.0.1:4533/rest/getRawLyricsList?v=1.16.1&c=demo&apiKey=demo&id=42&f=json'
```

| Song | What to expect |
| --- | --- |
| `42` | Two 290-byte TTML editions with different digests and a 15-byte LRC file without a digest |
| `43` | An empty list. Requesting `r2` for this song returns error `70`. |
| `44` | Access denied. Both operations return error `50`. |

### What the examples cover

The [server](examples/server/main.go) and [client](examples/client/main.go)
share [JSON and XML types](examples/wire/types.go). Both run locally using a
fixed demo API key.

- **Server.** `getRawLyricsList` and `getRawLyricsFile` operate on a small
  in-memory catalog. Discovery is public. Both lyrics endpoints check
  song access on every request using fixed rules. A real deployment needs
  its own library index, authentication, and permissions.
- **Client.** The client discovers v1, reads the JSON list, and selects a
  file by format and optional ID. It checks the response status, media type,
  byte count, and any supplied digest before writing to stdout. The 1 MiB
  limit and preference for higher priority are local choices.

The examples omit caching and conditional requests. The client leaves parsing
and rendering to the player. If v1 is unavailable or no file matches, it
reports the problem and exits without calling `getLyricsBySongId`.

## License

The specification, example code, and sample file are licensed under the
[Apache License, Version 2.0](LICENSE).
