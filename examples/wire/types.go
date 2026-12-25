// Package wire defines the JSON and XML data shared by the two examples.
package wire

import "encoding/xml"

type Envelope struct {
	Result Response `json:"subsonic-response"`
}

type Extension struct {
	Name     string `json:"name" xml:"name,attr"`
	Versions []int  `json:"versions" xml:"versions"`
}

type Pair struct {
	Key   string `json:"key" xml:"key,attr"`
	Value string `json:"value" xml:"value,attr"`
}

type Descriptor struct {
	ID          string    `json:"lyricsId" xml:"lyricsId,attr"`
	Format      string    `json:"format" xml:"format,attr"`
	Size        *int      `json:"size" xml:"size,attr"` // nil means missing, zero means empty.
	Hash        string    `json:"hash,omitempty" xml:"hash,attr,omitempty"`
	PrimaryLang string    `json:"primaryLang,omitempty" xml:"primaryLang,attr,omitempty"`
	Label       string    `json:"label,omitempty" xml:"label,attr,omitempty"`
	Priority    int       `json:"priority,omitempty" xml:"priority,attr,omitempty"`
	MediaType   string    `json:"mediaType,omitempty" xml:"mediaType,attr,omitempty"`
	Charset     string    `json:"charset,omitempty" xml:"charset,attr,omitempty"`
	Langs       Languages `json:"langs,omitempty" xml:"langs,omitempty"`
	Custom      []Pair    `json:"custom,omitempty" xml:"custom"`
}

// Omit the XML wrapper entirely when the file has no language tags.
type Languages []string

func (langs Languages) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(struct {
		Tags []string `xml:"lang"`
	}{langs}, start)
}

type List struct {
	Files []Descriptor `json:"lyricsFiles" xml:"lyricsFiles"`
}

type Error struct {
	Code int `json:"code" xml:"code,attr"`
}

type Response struct {
	XMLName       xml.Name    `json:"-" xml:"subsonic-response"`
	Status        string      `json:"status" xml:"status,attr"`
	Version       string      `json:"version" xml:"version,attr"`
	Type          string      `json:"type" xml:"type,attr"`
	ServerVersion string      `json:"serverVersion" xml:"serverVersion,attr"`
	OpenSubsonic  bool        `json:"openSubsonic" xml:"openSubsonic,attr"`
	Extensions    []Extension `json:"openSubsonicExtensions,omitempty" xml:"openSubsonicExtensions"`
	List          *List       `json:"rawLyricsList,omitempty" xml:"rawLyricsList"`
	Error         *Error      `json:"error,omitempty" xml:"error"`
}
