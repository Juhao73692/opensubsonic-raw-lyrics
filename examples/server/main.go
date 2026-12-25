// Run from the repository root with go run ./examples/server.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/rawlyrics/examples/wire"
)

type file struct {
	info wire.Descriptor
	data []byte
}

// Both operations receive only the files visible for the authorized song.
func getRawLyricsList(w http.ResponseWriter, format string, files []file) {
	items := make([]wire.Descriptor, len(files)) // An empty JSON list must be [].
	for i, f := range files {
		items[i] = f.info
	}
	respond(w, format, wire.Response{List: &wire.List{Files: items}})
}

func getRawLyricsFile(w http.ResponseWriter, lyricsID string, files []file) {
	for _, f := range files {
		if f.info.ID == lyricsID {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(f.data)
			return
		}
	}
	respond(w, "xml", wire.Response{Error: &wire.Error{Code: 70}})
}

func main() {
	original, err := os.ReadFile("examples/opaque.ttml")
	if err != nil {
		log.Fatal(err)
	}
	songs := catalog(original)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /rest/{operation}", func(w http.ResponseWriter, r *http.Request) {
		op := strings.TrimSuffix(r.PathValue("operation"), ".view")
		q := r.URL.Query() // Already decoded once. Keep both IDs verbatim.
		format := q.Get("f")
		switch op {
		case "getOpenSubsonicExtensions":
			respond(w, format, wire.Response{Extensions: []wire.Extension{
				{Name: "rawLyrics", Versions: []int{1}},
				{Name: "apiKeyAuthentication", Versions: []int{1}},
			}})
			return
		case "getRawLyricsFile":
			format = "xml" // Includes authentication and authorization errors.
		case "getRawLyricsList":
		default:
			http.NotFound(w, r)
			return
		}

		// Repeat authentication and song authorization on every request.
		fail := func(code int) { respond(w, format, wire.Response{Error: &wire.Error{Code: code}}) }
		id, lyricsID := q.Get("id"), q.Get("lyricsId")
		switch {
		case q.Has("apiKey") && (q.Has("u") || q.Has("p") || q.Has("t") || q.Has("s")):
			fail(43)
		case q.Get("apiKey") != "demo":
			fail(44)
		case id == "" || (op == "getRawLyricsFile" && lyricsID == ""):
			fail(10)
		case id == "44":
			fail(50)
		case songs[id] == nil: // Song 43 has a non-nil, empty list.
			fail(70)
		case op == "getRawLyricsList":
			getRawLyricsList(w, format, songs[id])
		default:
			getRawLyricsFile(w, lyricsID, songs[id])
		}
	})
	server := http.Server{Addr: "127.0.0.1:4533", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func respond(w http.ResponseWriter, format string, result wire.Response) {
	result.Version, result.Type, result.ServerVersion = "1.16.1", "ExampleServer", "1.0"
	result.OpenSubsonic = true
	result.Status = "ok"
	if result.Error != nil {
		result.Status = "failed"
	}
	if format == "json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(wire.Envelope{Result: result})
		return
	}
	w.Header().Set("Content-Type", "text/xml")
	xml.NewEncoder(w).Encode(result)
}

// Reproduce the three descriptors in SPEC-v1.md §3.1.
func catalog(original []byte) map[string][]file {
	alternate := bytes.Replace(original, []byte(`demo:mark="001"`), []byte(`demo:mark="002"`), 1)
	lrc := []byte("[00:01.00]Test\n")
	ttml := func(data []byte, info wire.Descriptor) file {
		size := len(data)
		info.Format, info.Size, info.PrimaryLang = "ttml", &size, "ja"
		info.Hash = fmt.Sprintf("%x", sha256.Sum256(data))
		return file{info, data}
	}
	lrcSize := len(lrc)
	return map[string][]file{
		"42": {
			ttml(alternate, wire.Descriptor{ID: "r1", Label: "Edition A", Priority: 10}),
			ttml(original, wire.Descriptor{
				ID: "r2", Label: "Edition B", Priority: 20, Langs: wire.Languages{"ja"},
				MediaType: "application/ttml+xml", Charset: "UTF-8",
				Custom: []wire.Pair{{Key: "edition", Value: "B"}},
			}),
			{wire.Descriptor{ID: "r3", Format: "lrc", Size: &lrcSize}, lrc},
		},
		"43": {},
	}
}
