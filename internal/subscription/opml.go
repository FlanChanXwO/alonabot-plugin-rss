package subscription

import (
	"encoding/xml"
	"fmt"
	"io"
)

// Outline 保存 OPML 中的订阅标题和源地址。
type Outline struct {
	Title    string    `xml:"title,attr,omitempty"`
	Text     string    `xml:"text,attr,omitempty"`
	URL      string    `xml:"xmlUrl,attr,omitempty"`
	Type     string    `xml:"type,attr,omitempty"`
	Children []Outline `xml:"outline"`
}
type opmlDocument struct {
	XMLName  xml.Name  `xml:"opml"`
	Version  string    `xml:"version,attr"`
	Title    string    `xml:"head>title"`
	Outlines []Outline `xml:"body>outline"`
}

// ReadOPML 展平分组中的 RSS 订阅。
func ReadOPML(r io.Reader) ([]Outline, error) {
	var document opmlDocument
	if err := xml.NewDecoder(r).Decode(&document); err != nil {
		return nil, fmt.Errorf("decode OPML: %w", err)
	}
	if document.XMLName.Local != "opml" {
		return nil, fmt.Errorf("expected OPML document")
	}
	result := make([]Outline, 0)
	var visit func([]Outline)
	visit = func(outlines []Outline) {
		for _, outline := range outlines {
			if outline.URL != "" {
				result = append(result, outline)
			}
			visit(outline.Children)
		}
	}
	visit(document.Outlines)
	return result, nil
}

// WriteOPML 编码当前目标的订阅列表。
func WriteOPML(w io.Writer, rows []Listing) error {
	document := opmlDocument{Version: "2.0", Title: "RSS subscriptions"}
	for _, row := range rows {
		document.Outlines = append(document.Outlines, Outline{Title: row.Source.Title, Text: row.Source.Title, URL: row.Source.URL, Type: "rss"})
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(document); err != nil {
		return fmt.Errorf("encode OPML: %w", err)
	}
	return encoder.Flush()
}
