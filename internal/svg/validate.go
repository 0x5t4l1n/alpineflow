package svg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var forbidden = map[string]bool{"script": true, "foreignobject": true, "image": true, "iframe": true, "style": true, "a": true}

var urlRef = regexp.MustCompile(`url\(#([^)]+)\)`)

// Validate checks XML well-formedness, unique ids, resolvable internal
// references and the absence of anything a GitHub README would reject.
func Validate(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	ids := map[string]bool{}
	var refs []string
	root := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("xml: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		name := strings.ToLower(se.Name.Local)
		if !root {
			root = true
			if name != "svg" {
				return fmt.Errorf("root element is %q, want svg", name)
			}
			hasVB := false
			for _, a := range se.Attr {
				if a.Name.Local == "viewBox" {
					hasVB = true
				}
			}
			if !hasVB {
				return fmt.Errorf("missing viewBox")
			}
		}
		if forbidden[name] {
			return fmt.Errorf("forbidden element <%s>", name)
		}
		for _, a := range se.Attr {
			switch {
			case a.Name.Local == "id":
				if ids[a.Value] {
					return fmt.Errorf("duplicate id %q", a.Value)
				}
				ids[a.Value] = true
			case a.Name.Local == "href":
				if !strings.HasPrefix(a.Value, "#") {
					return fmt.Errorf("external reference %q", a.Value)
				}
				refs = append(refs, a.Value[1:])
			case strings.HasPrefix(a.Name.Local, "on"):
				return fmt.Errorf("event handler attribute %q", a.Name.Local)
			}
			for _, m := range urlRef.FindAllStringSubmatch(a.Value, -1) {
				refs = append(refs, m[1])
			}
			if strings.Contains(a.Value, "http://") || strings.Contains(a.Value, "https://") {
				if !(name == "svg" && a.Name.Local == "xmlns") && a.Name.Space != "xmlns" {
					return fmt.Errorf("external url in attribute %s", a.Name.Local)
				}
			}
		}
	}
	if !root {
		return fmt.Errorf("empty document")
	}
	for _, r := range refs {
		if !ids[r] {
			return fmt.Errorf("unresolved reference #%s", r)
		}
	}
	return nil
}
