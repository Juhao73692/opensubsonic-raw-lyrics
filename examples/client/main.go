// Run with go run ./examples/client > received.ttml.
// Diagnostics go to stderr. Only verified file bytes go to stdout.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"example.com/rawlyrics/examples/wire"
)

const maxBytes = 1 << 20 // Local client policy, independent of the protocol.

var client = http.Client{Timeout: 10 * time.Second}

func main() {
	song := flag.String("id", "42", "song ID")
	format := flag.String("format", "ttml", "supported format")
	edition := flag.String("lyrics-id", "", "select a specific edition of this format")
	flag.Parse()

	if !supportsRawLyrics() {
		log.Fatal("rawLyrics v1 unavailable, use the player's existing lyrics path")
	}
	result := structured("getRawLyricsList", url.Values{"id": {*song}})
	if result.List == nil || result.List.Files == nil {
		log.Fatal("missing lyricsFiles array")
	}
	selected := selectFile(result.List.Files, *format, *edition)
	data := download(*song, selected)
	fmt.Fprintf(os.Stderr, "Selected %q (%s, %d bytes)\n", selected.ID, selected.Format, len(data))
	_, err := os.Stdout.Write(data)
	check(err)
}

func supportsRawLyrics() bool {
	discovery := structured("getOpenSubsonicExtensions", url.Values{})
	for _, ext := range discovery.Extensions {
		if ext.Name == "rawLyrics" && slices.Contains(ext.Versions, 1) {
			return true
		}
	}
	return false
}

// An explicit ID restricts the choice to that edition. Otherwise prefer higher priority.
func selectFile(files []wire.Descriptor, format, edition string) wire.Descriptor {
	if len(files) == 0 {
		log.Fatal("no lyrics files for this song")
	}
	var best wire.Descriptor
	for _, f := range files {
		if f.ID == "" || f.Format != format || (edition != "" && f.ID != edition) {
			continue
		}
		if f.Size == nil || *f.Size < 0 || *f.Size > maxBytes {
			continue
		}
		if best.ID == "" || f.Priority > best.Priority {
			best = f
		}
	}
	if best.ID == "" {
		log.Fatal("no matching edition within the size limit")
	}
	return best
}

func download(song string, entry wire.Descriptor) []byte {
	resp := request("getRawLyricsFile", url.Values{"id": {song}, "lyricsId": {entry.ID}})
	defer resp.Body.Close()
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	check(err)
	if media == "text/xml" {
		var result wire.Response
		check(xml.NewDecoder(io.LimitReader(resp.Body, maxBytes)).Decode(&result))
		if result.Status == "failed" && result.Error != nil {
			log.Fatalf("getRawLyricsFile returned OpenSubsonic error %d", result.Error.Code)
		}
	}
	if resp.StatusCode != http.StatusOK || media != "application/octet-stream" {
		log.Fatalf("unexpected download response (%s, %s)", resp.Status, media)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(*entry.Size)+1))
	check(err)
	if len(data) != *entry.Size || (entry.Hash != "" && fmt.Sprintf("%x", sha256.Sum256(data)) != entry.Hash) {
		log.Fatal("download differs from the listing, refresh the list")
	}
	return data
}

func request(op string, params url.Values) *http.Response {
	params.Set("v", "1.16.1")
	params.Set("c", "RawLyricsExample")
	params.Set("f", "json")
	if op != "getOpenSubsonicExtensions" {
		params.Set("apiKey", "demo")
	}
	// Encode each value exactly once. A literal '+' is already encoded as %2B.
	query := strings.ReplaceAll(params.Encode(), "+", "%20")
	resp, err := client.Get("http://127.0.0.1:4533/rest/" + op + "?" + query)
	check(err)
	return resp
}

func structured(op string, params url.Values) wire.Response {
	resp := request(op, params)
	defer resp.Body.Close()
	var body wire.Envelope
	check(json.NewDecoder(io.LimitReader(resp.Body, maxBytes)).Decode(&body))
	if body.Result.Error != nil {
		log.Fatalf("%s returned OpenSubsonic error %d", op, body.Result.Error.Code)
	}
	if resp.StatusCode != http.StatusOK || body.Result.Status != "ok" {
		log.Fatalf("%s failed (%s)", op, resp.Status)
	}
	return body.Result
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
