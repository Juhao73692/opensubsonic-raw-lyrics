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
)

type extension struct {
	Name     string `json:"name" xml:"name,attr"`
	Versions []int  `json:"versions" xml:"versions"`
}

type pair struct {
	Key   string `json:"key" xml:"key,attr"`
	Value string `json:"value" xml:"value,attr"`
}

type descriptor struct {
	ID          string     `json:"lyricsId" xml:"lyricsId,attr"`
	Format      string     `json:"format" xml:"format,attr"`
	Size        int        `json:"size" xml:"size,attr"`
	Hash        string     `json:"hash,omitempty" xml:"hash,attr,omitempty"`
	PrimaryLang string     `json:"primaryLang,omitempty" xml:"primaryLang,attr,omitempty"`
	Label       string     `json:"label,omitempty" xml:"label,attr,omitempty"`
	Priority    int        `json:"priority,omitempty" xml:"priority,attr,omitempty"`
	MediaType   string     `json:"mediaType,omitempty" xml:"mediaType,attr,omitempty"`
	Charset     string     `json:"charset,omitempty" xml:"charset,attr,omitempty"`
	Langs       *languages `json:"langs,omitempty" xml:"langs,omitempty"`
	Custom      []pair     `json:"custom,omitempty" xml:"custom"`
}

// Omit the XML wrapper entirely when the descriptor has no language list.
type languages []string

func (langs languages) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(struct {
		Tags []string `xml:"lang"`
	}{langs}, start)
}

type list struct {
	Files []descriptor `json:"lyricsFiles" xml:"lyricsFiles"`
}

type apiError struct {
	Code int `json:"code" xml:"code,attr"`
}

type response struct {
	XMLName       xml.Name    `json:"-" xml:"subsonic-response"`
	Status        string      `json:"status" xml:"status,attr"`
	Version       string      `json:"version" xml:"version,attr"`
	Type          string      `json:"type" xml:"type,attr"`
	ServerVersion string      `json:"serverVersion" xml:"serverVersion,attr"`
	OpenSubsonic  bool        `json:"openSubsonic" xml:"openSubsonic,attr"`
	Extensions    []extension `json:"openSubsonicExtensions,omitempty" xml:"openSubsonicExtensions"`
	List          *list       `json:"rawLyricsList,omitempty" xml:"rawLyricsList"`
	Error         *apiError   `json:"error,omitempty" xml:"error"`
}

func writeResponse(w http.ResponseWriter, format string, result response) {
	result.Version, result.Type, result.ServerVersion = "1.16.1", "ExampleServer", "1.0"
	result.OpenSubsonic = true
	result.Status = "ok"
	if result.Error != nil {
		result.Status = "failed"
	}
	if format == "json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]response{"subsonic-response": result})
		return
	}
	w.Header().Set("Content-Type", "text/xml")
	xml.NewEncoder(w).Encode(result)
}

type file struct {
	info descriptor
	data []byte
}

func catalog(original []byte) map[string][]file {
	alternate := bytes.Replace(original, []byte(`demo:mark="001"`), []byte(`demo:mark="002"`), 1)
	lrc := []byte("[00:01.00]Test\n")
	return map[string][]file{
		"42": {
			{descriptor{ID: "r1", Format: "ttml", Size: len(alternate), PrimaryLang: "ja",
				Label: "Edition A", Priority: 10, Hash: fmt.Sprintf("%x", sha256.Sum256(alternate))}, alternate},
			{descriptor{ID: "r2", Format: "ttml", Size: len(original), PrimaryLang: "ja",
				Label: "Edition B", Priority: 20, Hash: fmt.Sprintf("%x", sha256.Sum256(original)),
				MediaType: "application/ttml+xml", Charset: "UTF-8", Langs: &languages{"ja"},
				Custom: []pair{{Key: "edition", Value: "B"}}}, original},
			{descriptor{ID: "r3", Format: "lrc", Size: len(lrc)}, lrc},
		},
		"43": {},
	}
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
			writeResponse(w, format, response{Extensions: []extension{
				{"rawLyrics", []int{1}}, {"apiKeyAuthentication", []int{1}},
			}})
			return
		case "getRawLyricsFile":
			format = "xml" // All download errors use XML, even for f=json.
		case "getRawLyricsList":
		default:
			http.NotFound(w, r)
			return
		}
		fail := func(code int) { writeResponse(w, format, response{Error: &apiError{Code: code}}) }

		// A single demo account can read songs 42 and 43.
		id, lyricsID := q.Get("id"), q.Get("lyricsId")
		if q.Has("apiKey") && (q.Has("u") || q.Has("p") || q.Has("t") || q.Has("s")) {
			fail(43)
			return
		}
		if q.Get("apiKey") != "demo" {
			fail(44)
			return
		}
		if id == "" || (op == "getRawLyricsFile" && lyricsID == "") {
			fail(10)
			return
		}
		// Repeat the song access check on every request, before looking up a file.
		if id == "44" {
			fail(50)
			return
		}
		files, ok := songs[id]
		if !ok {
			fail(70)
			return
		}
		if op == "getRawLyricsList" {
			items := make([]descriptor, len(files)) // Emit [] for song 43.
			for i, f := range files {
				items[i] = f.info
			}
			writeResponse(w, format, response{List: &list{Files: items}})
			return
		}
		for _, f := range files {
			if f.info.ID == lyricsID {
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Write(f.data)
				return
			}
		}
		fail(70)
	})
	server := http.Server{Addr: "127.0.0.1:4533", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
