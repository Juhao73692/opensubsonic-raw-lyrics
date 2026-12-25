# RawLyrics for OpenSubsonic

RawLyrics lets a player list the original lyrics files for a song, choose an
edition, and download it byte for byte.

**Community proposal** · Extension `rawLyrics` · Version `1`

[Specification](SPEC-v1.md) · [Go client](examples/client/main.go) · [Go server](examples/server/main.go)

## Why retrieve the original file?

A song can have two Japanese TTML editions with the same words and timing.
One edition might include annotations that only a particular player understands.
A server that converts both editions to structured lines can lose those
annotations. With RawLyrics, the player can select either edition and interpret
the original markup itself.

The existing [`songLyrics` extension](https://opensubsonic.github.io/docs/extensions/songlyrics/)
continues to serve structured lyrics. Servers can offer either extension or both.
Existing clients can keep using the same endpoints.

## How it works

1. Call [`getOpenSubsonicExtensions`](https://opensubsonic.github.io/docs/endpoints/getopensubsonicextensions/)
   and look for `rawLyrics` with `1` in its `versions` array. If there is no
   common version, keep using the player's existing lyrics path.
2. Call `getRawLyricsList?id=42&f=json`. Each entry in
   `rawLyricsList.lyricsFiles` contains a `lyricsId`, a `format`, and a byte
   count (`size`). Optional fields include language, priority, an encoding
   hint, and a SHA-256 digest.
3. Call `getRawLyricsFile?id=42&lyricsId=r2` for the chosen entry. The server
   checks song access again and looks up the exact ID in that song's current
   list. Accept a new file only on HTTP 200 with `application/octet-stream`.
   An XML error can also arrive with HTTP 200.

These calls omit common parameters for brevity. Discovery is public. Both
new endpoints require authentication. See the [JSON and XML examples](SPEC-v1.md#31-json-example)
and [download rules](SPEC-v1.md#5-retrieving-a-lyrics-file) for details.

## Try it locally

Use Go 1.22 or later. Both examples use only the standard library. Run all
commands from the repository root.

Start the server in one terminal.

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

The server listens on `127.0.0.1:4533` and uses a fixed local demo key.
Stop it with Ctrl+C. The examples cover discovery, listing and retrieval.
A real server supplies its own authentication and library permissions.
The client's 1 MiB limit and preference for higher priority are local choices.

## License

The specification, example code, and sample file are licensed under the
[Apache License, Version 2.0](LICENSE).
