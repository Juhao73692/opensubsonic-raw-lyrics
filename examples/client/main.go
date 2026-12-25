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
)

const maxBytes = 1 << 20 // Local client policy, independent of the protocol.

var client = http.Client{Timeout: 10 * time.Second}

type descriptor struct {
	ID       string `json:"lyricsId"`
	Format   string `json:"format"`
	Size     *int   `json:"size"` // Distinguish a missing size from a zero-byte file.
	Hash     string `json:"hash"`
	Priority int    `json:"priority"`
}

type failure struct {
	Code int `json:"code" xml:"code,attr"`
}

type response struct {
	Status     string   `json:"status" xml:"status,attr"`
	Error      *failure `json:"error" xml:"error"`
	Extensions []struct {
		Name     string `json:"name"`
		Versions []int  `json:"versions"`
	} `json:"openSubsonicExtensions"`
	List struct {
		Files []descriptor `json:"lyricsFiles"`
	} `json:"rawLyricsList"`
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
	if err != nil {
		log.Fatal(err)
	}
	return resp
}

func structured(op string, params url.Values) response {
	resp := request(op, params)
	defer resp.Body.Close()
	var body struct {
		Result response `json:"subsonic-response"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBytes)).Decode(&body); err != nil {
		log.Fatal(err)
	}
	if body.Result.Error != nil {
		log.Fatalf("%s returned OpenSubsonic error %d", op, body.Result.Error.Code)
	}
	if resp.StatusCode != http.StatusOK || body.Result.Status != "ok" {
		log.Fatalf("%s failed (%s)", op, resp.Status)
	}
	return body.Result
}

func download(song string, entry descriptor) []byte {
	resp := request("getRawLyricsFile", url.Values{"id": {song}, "lyricsId": {entry.ID}})
	defer resp.Body.Close()
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil {
		log.Fatal(err)
	}
	if media == "text/xml" {
		var result response
		if err := xml.NewDecoder(io.LimitReader(resp.Body, maxBytes)).Decode(&result); err != nil {
			log.Fatal(err)
		}
		if result.Status == "failed" && result.Error != nil {
			log.Fatalf("getRawLyricsFile returned OpenSubsonic error %d", result.Error.Code)
		}
	}
	if resp.StatusCode != http.StatusOK || media != "application/octet-stream" {
		log.Fatalf("unexpected download response (%s, %s)", resp.Status, media)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(*entry.Size)+1))
	if err != nil {
		log.Fatal(err)
	}
	if len(data) != *entry.Size || (entry.Hash != "" && fmt.Sprintf("%x", sha256.Sum256(data)) != entry.Hash) {
		log.Fatal("download differs from the listing, refresh the list")
	}
	return data
}

func main() {
	song := flag.String("id", "42", "song ID")
	format := flag.String("format", "ttml", "supported format")
	edition := flag.String("lyrics-id", "", "select a specific edition of this format")
	flag.Parse()

	discovery := structured("getOpenSubsonicExtensions", url.Values{})
	var supported bool
	for _, ext := range discovery.Extensions {
		if ext.Name == "rawLyrics" && slices.Contains(ext.Versions, 1) {
			supported = true
			break
		}
	}
	if !supported {
		log.Fatal("rawLyrics v1 unavailable, use the player's existing lyrics path")
	}

	files := structured("getRawLyricsList", url.Values{"id": {*song}}).List.Files
	if files == nil {
		log.Fatal("missing lyricsFiles array")
	}
	if len(files) == 0 {
		log.Fatal("no lyrics files for this song")
	}
	var selected *descriptor
	for _, f := range files {
		if f.ID == "" || f.Format != *format || f.Size == nil || *f.Size < 0 || *f.Size > maxBytes {
			continue
		}
		if *edition != "" && f.ID != *edition {
			continue
		}
		if selected == nil || f.Priority > selected.Priority {
			selected = &f
		}
	}
	if selected == nil {
		log.Fatal("no matching edition within the size limit")
	}
	data := download(*song, *selected)
	fmt.Fprintf(os.Stderr, "Selected %q (%s, %d bytes)\n", selected.ID, selected.Format, len(data))
	if _, err := os.Stdout.Write(data); err != nil {
		log.Fatal(err)
	}
}
