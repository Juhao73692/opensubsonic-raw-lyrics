# RawLyrics for OpenSubsonic

**Specification v1** · Extension name `rawLyrics` · Extension version **1**

## Abstract

RawLyrics lets a client list the original lyrics files associated with a song
and retrieve a selected edition byte for byte. Each lyrics file has a distinct
identifier, even when several editions share a format and language. The
server can deliver the original bytes without interpreting the lyrics.

## Status of this document

This is the RawLyrics project's v1 specification. It proposes an optional
extension for community review. OpenSubsonic has not adopted it.
Servers advertise **1** as the extension version. The Subsonic API version
in the request parameter `v` is independent of the extension version.

Examples and Appendix A are informative.

## Contents

1. [Scope and conventions](#1-scope-and-conventions)
2. [Discovery](#2-discovery)
3. [Listing lyrics files](#3-listing-lyrics-files)
4. [Lyrics file descriptors](#4-lyrics-file-descriptors)
5. [Retrieving a lyrics file](#5-retrieving-a-lyrics-file)
6. [Errors](#6-errors)
7. [Content changes and caching](#7-content-changes-and-caching)
8. [Security considerations](#8-security-considerations)
9. [References](#9-references)

[Appendix A. Interoperability examples](#appendix-a-interoperability-examples)

## 1. Scope and conventions

A *song* is an OpenSubsonic track identified by `id`.

A *lyrics file* is an original sequence of bytes registered with the server
as lyrics for one or more songs. The server identifies each lyrics file by
`lyricsId`.

A *descriptor* is a list entry that describes one lyrics file in the context
of a particular song. Section 3 defines how `rawLyricsList` carries these
descriptors in JSON and XML.

RawLyrics defines two operations.

| Operation | Required parameters | Successful result |
| --- | --- | --- |
| `getRawLyricsList` | `id` | One descriptor per lyrics file visible to the caller for the song |
| `getRawLyricsFile` | `id`, `lyricsId` | Original bytes of the selected lyrics file |

A server can provide structured lyrics separately. Implementing RawLyrics
does not require support for `songLyrics`, any particular lyrics format, or
conversion between formats. This extension leaves existing OpenSubsonic
operations unchanged.

The uppercase terms **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and
**MAY** carry the meanings defined by BCP 14 ([RFC 2119] and [RFC 8174]).
Lowercase uses have their ordinary meanings.

Both operations use the common parameters and authentication rules of the
[OpenSubsonic API]. Structured results use the OpenSubsonic [Response]
envelope. Request examples omit common parameters except where relevant.
A missing or empty required operation parameter results in error `10`.

Unless specified otherwise, field and parameter values in this extension are
case-sensitive. Where this specification defines a set of standard values for
a field rather than structured syntax, servers MUST output those values in
lowercase. In particular, predefined `format` values (Section 4.2) and
hexadecimal `hash` digests (Section 4.6) MUST be lowercase, while BCP 47
language tags (Section 4.3) use their canonical casing and match
case-sensitively.

### 1.1 Request parameter encoding

For both operations, clients MUST URL-encode each parameter name and value
independently, starting from the original strings. Clients SHOULD use UTF-8
and percent-encode every byte outside the unreserved set in [RFC 3986],
Section 2.3 (ASCII letters, digits, `-`, `.`, `_`, and `~`). The separators
between parameters (`&`) and between each name and value (`=`) remain literal.
For example, the recommended encoding of `?+;/` in a value is `%3F%2B%3B%2F`.

Servers MUST separate the encoded fields before decoding each name and
value exactly once. They MUST preserve the resulting identifiers without
trimming, case folding, Unicode normalization, or further URL decoding.
This rule includes decoding performed by a framework. In a query, clients
SHOULD encode a space as `%20` and a literal plus sign as `%2B`. In an
OpenSubsonic form POST body, `+` represents a space and `%2B` a literal plus.

JSON and XML descriptors carry the original `lyricsId` using the respective
format's escaping rules. For example, the identifier `a%2Bb` appears as
`a%2Bb` in a JSON string and as `lyricsId=a%252Bb` in the request. It is
distinct from `a+b`, sent as `lyricsId=a%2Bb`.

## 2. Discovery

A server advertising version 1 MUST implement both operations. It MUST include
an entry named `rawLyrics` with the integer `1` in its `versions` array in the
public [Discovery] response.

The following is one element of
`subsonic-response.openSubsonicExtensions`.

```json
{"name": "rawLyrics", "versions": [1]}
```

A client MUST check for a supported version before using this extension. If
the server does not advertise a version the client supports, the client MAY
use an existing lyrics operation. Support for `songLyrics` alone does not
imply support for RawLyrics.

## 3. Listing lyrics files

```http
GET /rest/getRawLyricsList?id=42&f=json HTTP/1.1
Host: music.example
```

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | string | Yes | Song identifier, as used by [getLyricsBySongId] |

The server MUST check the caller's access to the requested song under its
existing song access policy. If access is denied, the server MUST return
error `50` or `70` (Section 6) before looking up lyrics files.
On success, it MUST return a `subsonic-response`
with `status="ok"` and a `rawLyricsList` object. The list MUST contain exactly
one descriptor for each lyrics file associated with the song and visible to
the caller. The server MUST NOT merge entries on the basis of a shared
format, language, label, or digest.

The common `f` parameter selects the response format. XML is the default.
In JSON, `rawLyricsList.lyricsFiles` MUST be an array of descriptors, even
when it contains zero or one element. In XML, each descriptor MUST appear
as a separate `lyricsFiles` child of `rawLyricsList`.

An accessible song with no visible lyrics files yields a successful empty list.
The JSON payload member is `"rawLyricsList": {"lyricsFiles": []}`. The XML
element is `<rawLyricsList/>`. A client that recognizes no format in a
nonempty list can still use another lyrics operation.

### 3.1 JSON example

Song `42` has two Japanese TTML editions and one LRC file. The first
descriptor supplies only `primaryLang` for language information, the second
supplies both language fields and an encoding hint, and the third contains
only the required fields.

```json
{
  "subsonic-response": {
    "status": "ok",
    "version": "1.16.1",
    "type": "ExampleServer",
    "serverVersion": "1.0",
    "openSubsonic": true,
    "rawLyricsList": {
      "lyricsFiles": [
        {
          "lyricsId": "r1",
          "format": "ttml",
          "size": 290,
          "primaryLang": "ja",
          "label": "Edition A",
          "priority": 10,
          "hash": "2ba8a31487bfe8aff7a54baed9e05418fb95abf44a257ff3330e4cfdc5105984"
        },
        {
          "lyricsId": "r2",
          "format": "ttml",
          "size": 290,
          "primaryLang": "ja",
          "langs": ["ja"],
          "label": "Edition B",
          "priority": 20,
          "hash": "faecbd3efa0177e5df3d3c65efdea2d2fd3b1152bc1b8832652dac5c076cabe9",
          "mediaType": "application/ttml+xml",
          "charset": "UTF-8",
          "custom": [
            {"key": "edition", "value": "B"}
          ]
        },
        {
          "lyricsId": "r3",
          "format": "lrc",
          "size": 15
        }
      ]
    }
  }
}
```

### 3.2 XML example

The same request with `f=xml` returns the following representation.

```xml
<subsonic-response status="ok" version="1.16.1" type="ExampleServer"
                   serverVersion="1.0" openSubsonic="true">
  <rawLyricsList>
    <lyricsFiles lyricsId="r1" format="ttml" size="290"
                 primaryLang="ja" label="Edition A" priority="10"
                 hash="2ba8a31487bfe8aff7a54baed9e05418fb95abf44a257ff3330e4cfdc5105984"/>
    <lyricsFiles lyricsId="r2" format="ttml" size="290"
                 primaryLang="ja" label="Edition B" priority="20"
                 hash="faecbd3efa0177e5df3d3c65efdea2d2fd3b1152bc1b8832652dac5c076cabe9"
                 mediaType="application/ttml+xml" charset="UTF-8">
      <langs><lang>ja</lang></langs>
      <custom key="edition" value="B"/>
    </lyricsFiles>
    <lyricsFiles lyricsId="r3" format="lrc" size="15"/>
  </rawLyricsList>
</subsonic-response>
```

## 4. Lyrics file descriptors

Each descriptor MUST contain `lyricsId`, `format`, and `size`. All other fields
are optional. The table gives the JSON types. XML represents scalar fields
as attributes of `lyricsFiles`. Sections 4.3 and 4.5 define the two array
mappings.

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `lyricsId` | string | Yes | Nonempty identifier, unique among lyrics files currently registered on the server |
| `format` | string | Yes | Nonempty identifier for the lyrics format |
| `size` | integer | Yes | Length of the original lyrics file in bytes, zero or greater |
| `hash` | string | No | SHA-256 digest of the original bytes |
| `mediaType` | string | No | Media type of the lyrics file |
| `charset` | string | No | Advisory character encoding of the original file (Section 4.7) |
| `primaryLang` | string | No | Primary language of the lyrics file, when known |
| `langs` | array of strings | No | Languages present in the lyrics file, when known |
| `label` | string | No | Display name |
| `priority` | integer | No | Signed integer for server preference among lyrics files for this song |
| `custom` | array of objects | No | Additional key-value pairs |

### 4.1 Lyrics file identity

The server MUST assign a unique `lyricsId` to each distinct lyrics file
currently registered on that server. This requirement spans all songs,
libraries, and users, even when distinct lyrics files have identical bytes.
If several songs share one lyrics file, the server MUST use the same
`lyricsId` for that file in each song's list.

Reordering a list MUST NOT change any `lyricsId` value. The server MAY
preserve or change the identifier when a lyrics file is modified, moved,
or renamed. The generation and storage of identifiers are implementation-defined.

Servers SHOULD generate `lyricsId` values using only the unreserved
characters listed in Section 1.1. Clients MUST accept otherwise valid
identifiers containing other characters and encode them as specified in
Section 1.1. This recommendation places no restriction on song IDs (`id`).

An identifier is *retired* when the server no longer assigns it to any
currently registered lyrics file. Removing one song association does not
retire an identifier that remains in use elsewhere on the server.
A server SHOULD NOT reassign a retired `lyricsId` to another lyrics file.
Reassignment can cause a client using an earlier list to retrieve a
different edition or reuse a stale cached copy.

Clients MUST treat `lyricsId` as an opaque string and preserve its exact
value. A descriptor's position, label, format, and digest cannot establish
the identity of a lyrics file.

### 4.2 Format and media type

Servers SHOULD use the following standard `format` values where applicable,
and MUST output them in lowercase. `format` values are case-sensitive;
uppercase or mixed-case variants of these standard values (such as `TTML`
or `Lrc`) MUST NOT be used. The set is open: servers MAY supply other
nonempty format identifiers for formats not listed below. A client SHOULD
skip an entry with an unsupported format without rejecting the rest of the
list.

| Value | Format |
| --- | --- |
| `ttml` | Timed Text Markup Language |
| `lrc` | LRC |
| `elrc` | Enhanced LRC |
| `ass` | Advanced SubStation Alpha |
| `srt` | SubRip |
| `vtt` | WebVTT |
| `txt` | Plain text |
| `unknown` | Format undetermined |

For `mediaType`, servers SHOULD supply a standard MIME media type when one
is available. A client interpreting a value that matches the media type
syntax in [RFC 9110, Section 8.3.1] MUST apply that syntax, including the
rules for parameters and case-insensitive comparison of type and subtype.
Values outside that syntax are implementation-defined. Clients MAY ignore
unrecognized values.

The descriptor's `mediaType` describes the original lyrics file. Section 5
defines the HTTP media type used to deliver its bytes.

### 4.3 Languages

Both language fields describe the lyrics file. Its primary language can
differ from the language of the recording. A server MAY supply either
field, both fields, or neither. The server need not parse the lyrics file
to populate these fields.

- `primaryLang` identifies the primary language of the lyrics file. In XML,
  it is an attribute of `lyricsFiles`. If the primary language is unknown
  or no single language predominates, the server MAY omit this field.
- `langs` is an unordered list of one or more language tags. JSON uses an
  array even for a single language. XML uses one `langs` element containing
  a `lang` child for each tag. Clients MUST NOT infer primacy or a text
  role from the position of an entry.

The value of `primaryLang` and each entry in `langs` MUST be a valid BCP 47
language tag ([RFC 5646]) formatted in canonical form ([RFC 5646],
Section 4.5) with the recommended case conventions of [RFC 5646],
Section 2.1.1 (for example, `ja`, `zh-Hans`, or `zh-Hant-TW`). If a client
does not recognize a tag, it MAY ignore that language hint without
rejecting the descriptor.

Language tags in descriptors are compared case-sensitively in their
canonical form. If both fields are present, `primaryLang` MUST exactly
match one string in `langs`, including all subtags and casing. For example,
a descriptor with `"langs": ["zh-Hans", "ja"]` can specify
`"primaryLang": "ja"` or `"primaryLang": "zh-Hans"`, whereas `"zh"`,
`"zh-Hant"`, or `"zh-hans"` does not match.

### 4.4 Selection hints

A client MAY present `label` to the user. Labels can change or repeat.
Clients MUST NOT rely on a label for identification, validation, matching,
or automatic selection.

The server MAY supply `priority`, a signed integer, to recommend a lyrics
file for a given song. Higher values indicate stronger preference within
that song's list. An omitted value compares as `0`, and negative values indicate lower
preference than the default. Equal values express no preference between
entries. List position conveys no priority. A client MAY disregard the
recommendation.

### 4.5 Custom metadata

Each entry in `custom` MUST contain two strings, `key` and `value`. In XML,
each entry is a separate `custom` child of `lyricsFiles` with `key` and
`value` attributes. The semantics of these pairs are outside the scope of
this specification.

### 4.6 Size and digest

The server MUST compute `size` and, when present, `hash` over the same
sequence of original bytes. This includes any byte order mark, line endings,
comments, and embedded metadata. HTTP transfer and content codings are
outside this sequence. A size of zero denotes an empty lyrics file.

The server MAY omit `hash` from any descriptor. If present, the field MUST
contain the [SHA-256] digest encoded as exactly 64 lowercase hexadecimal
characters without a prefix. Changes to descriptor metadata alone do not
affect the digest.

### 4.7 Character encoding

The optional `charset` field is an advisory hint about the original
file's character encoding. A server MAY supply it independently of
`mediaType` and SHOULD use the most accurate information available.
A server need not detect the encoding. If the encoding is unknown, it
MUST omit `charset`. Omission implies no default, including UTF-8.
Neither `format` nor a language tag establishes the encoding of an LRC file.

When present, `charset` MUST be a nonempty name or alias in the
[IANA Character Sets] registry. Servers SHOULD use the preferred MIME
name where available. Clients MUST compare names case-insensitively
([RFC 9110], Section 8.3.2). If `mediaType` also includes an explicit
`charset` parameter, the server MUST use the same name in both places,
ignoring case. For example, `"charset": "GB18030"` can appear alone or
with `"mediaType": "text/plain; charset=gb18030"`.

Clients MAY use, ignore or override the hint, even if they recognize
the name and decoding succeeds. RawLyrics specifies no decoding order.
Clients MUST respect the file format's own encoding rules and MAY use
local detection, user preferences or other available information.
A client MUST NOT reject other entries merely because it cannot use
one file's hint.

This field applies only to the original file. It does not change request
encoding, the response envelope, the download media type or the bytes
used for `size` and `hash`. Servers MUST NOT transcode the file.

## 5. Retrieving a lyrics file

```http
GET /rest/getRawLyricsFile?id=42&lyricsId=r2 HTTP/1.1
Host: music.example
```

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | string | Yes | Identifier of the song whose list contains the selected entry |
| `lyricsId` | string | Yes | Exact `lyricsId` value from that entry |

Before issuing `getRawLyricsFile`, a client MAY inspect `size` in the
descriptor to decide whether to retrieve the lyrics file, such as to avoid
unexpectedly large downloads.

### 5.1 Request processing

After common authentication and required-parameter checks, a server MUST
perform the following steps in order.

1. **Authorize the song.** Check the caller's current access to `id` using
   the server's existing song access policy. If access is denied, return
   error `50` or `70` immediately, before looking up `lyricsId`. The choice
   of error code MUST NOT depend on whether the requested `lyricsId` exists,
   is valid, or is associated with the song. If the song does not exist,
   return error `70`.
2. **Check membership.** Look for a descriptor whose `lyricsId` exactly
   matches the requested value in the list that `getRawLyricsList` would
   return for this caller and this `id` at the time of the request. If
   there is no match, return error `70`. This rule applies even when the
   caller can access every song on the server.
3. **Deliver or validate the selected lyrics file.** Return the original
   bytes identified by the matching descriptor in the current list, or
   HTTP `304 Not Modified` when an HTTP conditional request precondition
   holds (Section 7). The server MUST NOT substitute another lyrics file,
   even one with the same format, language, or digest.

The membership check requires neither an internal HTTP request nor evidence
of a prior list request. The server MUST apply Steps 1 and 2 independently
on every retrieval, including when two songs share a lyrics file, and MUST
complete both checks before evaluating HTTP conditional request headers or
returning `304 Not Modified`.

### 5.2 Successful response

When delivering lyrics bytes, the server MUST return HTTP `200` with
`Content-Type: application/octet-stream`. After removal of HTTP transfer
and content codings, the response body MUST be byte-for-byte identical to
the selected lyrics file. This applies for every value of `f`. When a
conditional request indicates that the selected lyrics file is unchanged
(Section 7), the server MAY instead return HTTP `304 Not Modified` with no
message body.

Clients MUST verify that the HTTP status is `200` and the media type is
`application/octet-stream` before accepting a response body as a lyrics
file; when sending a conditional request, a client MAY also accept HTTP
`304 Not Modified` with no message body.

The server MUST NOT transcode the lyrics file, normalize text or line endings,
reserialize parsed lyrics, or wrap the bytes in JSON, XML, or Base64.
An XML declaration or a byte order mark in the original remains part of
the body.

For `r2` in Section 3.1, the response can begin with the following headers
when no content coding is applied.

```http
HTTP/1.1 200 OK
Content-Type: application/octet-stream
Content-Length: 290
```

The next 290 bytes after the header terminator are the contents of
[opaque.ttml](examples/opaque.ttml).

## 6. Errors

The numbers below are OpenSubsonic `error.code` values. This extension
introduces no new error codes. Common authentication and version errors
retain their meanings under the [OpenSubsonic API].

| Code | Condition |
| --- | --- |
| `10` | A required operation parameter is missing or empty. |
| `50` | The caller lacks access to the requested song. |
| `70` | The song does not exist, the server chooses this code for denied access, or the accessible song has no visible entry matching `lyricsId`. |
| `0` | Another server error prevents the operation, such as a temporary storage failure. |

For either operation, the server MUST return error `50` or `70` when song
access is denied. The server MAY choose either code. A nonexistent song
MUST yield error `70`. A client cannot infer from `70` alone that a song
does not exist.

For an accessible song, `getRawLyricsFile` MUST return error `70` whenever
the requested `lyricsId` is absent from the caller's list. This includes
an empty list, an unknown or retired identifier, and a lyrics file associated
only with another song. A temporary lookup failure MUST NOT be reported as
an empty list or a missing lyrics file. Omission of the optional digest
is not an error.

`getRawLyricsList` reports errors in the response format selected by `f`.
For `getRawLyricsFile`, the server MUST return a `text/xml` OpenSubsonic
error document on failure, even when the client requests `f=json`. This
follows the binary response convention of [download].

```xml
<subsonic-response status="failed" version="1.16.1" type="ExampleServer"
                   serverVersion="1.0" openSubsonic="true">
  <error code="70" message="No such lyrics"/>
</subsonic-response>
```

Clients MUST use the numeric error code for programmatic decisions. The
optional `message` is for human readers. A client MUST NOT accept an error
document as a lyrics file, even if the HTTP status is `200`. If a read fails
after the server starts sending lyrics bytes, it MUST abort the transfer
and MUST NOT append an error document. Clients MUST NOT store an interrupted
transfer as a complete lyrics file.

A failed lyrics request conveys no result for an audio stream or download.
After error `70`, a client MAY refresh the list for the same song.

## 7. Content changes and caching

Each descriptor reflects the state of a lyrics file at listing time.
Retrieval uses the current association between `id` and `lyricsId`, including
after an identifier has been reassigned. If the identifier still refers to
the same lyrics file and its contents are unchanged, the bytes
after HTTP decoding MUST match the listed `size` and any supplied `hash`.
A client that detects a discrepancy MAY refresh the list and compare the
new descriptor.

A server MAY provide `hash` in descriptors. When `hash` is provided, a
client that caches lyrics files SHOULD combine `lyricsId` and `hash` to
key or validate cached entries. When the server does not provide `hash`,
the server and client MAY use standard HTTP conditional requests
([RFC 9110]), such as `ETag`, `If-None-Match`, and `304 Not Modified`, to
revalidate cached copies on `getRawLyricsFile`. As required by Section 5.1,
the server MUST still complete song authorization and membership checks
before returning `304 Not Modified`. Cache retention and eviction remain up
to the client. An unchanged `lyricsId` and `size` alone cannot establish
that the bytes are unchanged.

Changing `charset` alone leaves the original bytes and their digest
unchanged. Clients MAY reuse validated bytes but SHOULD decode them
again if the effective encoding changes.

## 8. Security considerations

Knowing the value of `lyricsId` grants no access. A caller may have access
to a shared lyrics file through one song but lack access through another.
Performing the checks in Section 5.1 in order—including before returning
HTTP `304 Not Modified`—prevents the caller from using retrieval or
conditional requests to test which lyrics files are associated with an
inaccessible song or to retain access after permission is revoked.

A server can conceal a song's existence by returning `70` for both denied
and nonexistent songs and using the same error message for both. This
allows a server to rely on a lookup scoped to the caller's libraries
without a privileged existence check.

A lyrics file can contain arbitrary bytes that the server has never parsed,
and this specification imposes no maximum file size. Clients should treat
the contents and display metadata as untrusted input. Before issuing
`getRawLyricsFile`, a client MAY inspect `size` in the descriptor to decide
whether to fetch the lyrics file and guard against oversized downloads. The
optional digest allows comparison with the bytes described in the list. It
makes no assertion about authorship.

## 9. References

### Normative references

- [OpenSubsonic API] — Common parameters, authentication, and error handling.
- [Response] — OpenSubsonic response envelope.
- [Discovery] — `getOpenSubsonicExtensions`.
- [RFC 2119] and [RFC 8174] — BCP 14 requirement terms.
- [RFC 3986] — URI Generic Syntax, Sections 2.1–2.4 (percent-encoding,
  reserved and unreserved characters, and when to encode or decode).
- [RFC 5646] — BCP 47, Tags for Identifying Languages.
- [IANA Character Sets] — Registered character encoding names and aliases.
- [RFC 9110] — HTTP Semantics (media types and charsets, Sections 8.3.1 and 8.3.2; validators and
  conditional requests, Sections 8.8, 13, and 15.4.5).
- [SHA-256] — NIST FIPS 180-4, Secure Hash Standard.

### Informative references

- [getLyricsBySongId] — Structured lyrics by song identifier.
- [download] — OpenSubsonic binary response and XML error convention.

## Appendix A. Interoperability examples

The following examples use the identifiers from Section 3.1. Each row is
independent.

| Setup | Request or change | Expected result |
| --- | --- | --- |
| Song `42` is accessible. | List order changes from `r1, r2, r3` to `r2, r3, r1`. Request `id=42&lyricsId=r2`. | The client receives the same `r2` bytes. |
| The caller can access `42` and `43`. Only `42` lists `r2`. | Request `id=43&lyricsId=r2`. | Error `70`. |
| Both songs list `r2`. Access to `42` has been revoked. | Request `id=42&lyricsId=r2`, then `id=43&lyricsId=r2`. | Error `50` or `70` for `42`. The request for `43` succeeds. |
| Access to `42` is denied under a fixed policy. Only `r2` is associated with `42`. | Request `r2`, an unrelated file, and an unknown ID for `42`. | All three requests return the same error code, either `50` or `70`. |
| The server retires `r2` and leaves it unassigned. Song `42` remains accessible. | Request `id=42&lyricsId=r2`. | Error `70`. |
| The server exceptionally reassigns `r2` to a new edition visible for song `42`. | Request `id=42&lyricsId=r2` using the earlier list. | The client receives the new edition. This is the risk described in Section 4.1. |
| Song `42` is accessible and its lyrics list is empty. | List the lyrics files, then request `id=42&lyricsId=r2`. | Successful empty list, then error `70`. |
| The server supplies no digest for `r3`. | Request `id=42&lyricsId=r3`. | The original 15 bytes. |
| The server supplies no digest for `r3` and returns an `ETag`. | Repeat `id=42&lyricsId=r3` with matching `If-None-Match`; then revoke access to `42` and repeat again. | HTTP `304 Not Modified` with no body while accessible; error `50` or `70` after access is revoked. |

An LRC file containing the bytes `C2 A9` after a timestamp can be
decoded as either U+6F0F with GB18030 or U+00A9 with UTF-8. Both decodings
are valid. A client may follow a `charset="GB18030"` hint or choose
UTF-8 based on a user preference. Both choices use the same bytes.

For a separate request encoding example, song `a+b? #` lists two files with IDs
`r+&;/1` and `r%2B&;/1`. These requests select the first and second file,
respectively.

```http
GET /rest/getRawLyricsFile?id=a%2Bb%3F%20%23&lyricsId=r%2B%26%3B%2F1 HTTP/1.1
GET /rest/getRawLyricsFile?id=a%2Bb%3F%20%23&lyricsId=r%252B%26%3B%2F1 HTTP/1.1
```

To verify byte preservation, register [opaque.ttml](examples/opaque.ttml)
as `r2`. Save the complete response body after removing HTTP codings as
`received.ttml`. From the repository root, run the following commands.

```sh
cmp examples/opaque.ttml received.ttml
shasum -a 256 examples/opaque.ttml received.ttml
```

The comparison should succeed. Both digests should equal the `hash` of
`r2` in Section 3.1. Replacing only the ASCII digits `001` in the
`demo:mark` attribute with `002` produces the bytes of `r1`. These
lyrics files have the same size and different digests.

[OpenSubsonic API]: https://opensubsonic.github.io/docs/api-reference/
[Response]: https://opensubsonic.github.io/docs/responses/subsonic-response/
[Discovery]: https://opensubsonic.github.io/docs/endpoints/getopensubsonicextensions/
[getLyricsBySongId]: https://opensubsonic.github.io/docs/endpoints/getlyricsbysongid/
[download]: https://opensubsonic.github.io/docs/endpoints/download/
[RFC 2119]: https://www.rfc-editor.org/rfc/rfc2119.html
[RFC 3986]: https://www.rfc-editor.org/rfc/rfc3986.html
[RFC 5646]: https://www.rfc-editor.org/rfc/rfc5646.html
[RFC 8174]: https://www.rfc-editor.org/rfc/rfc8174.html
[IANA Character Sets]: https://www.iana.org/assignments/character-sets/
[RFC 9110]: https://www.rfc-editor.org/rfc/rfc9110.html
[RFC 9110, Section 8.3.1]: https://www.rfc-editor.org/rfc/rfc9110.html#section-8.3.1
[SHA-256]: https://csrc.nist.gov/pubs/fips/180-4/upd1/final
