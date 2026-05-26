package render

import (
	"html/template"
	"io"
	"net/http"
)

// Engine is the generic interface for all responses.
type Engine interface {
	Render(w io.Writer, v interface{}) error
}

// Head defines the basic ContentType and Status fields.
type Head struct {
	ContentType string
	Status      int
}

// Data built-in renderer.
type Data struct {
	Head
}

// HTML built-in renderer.
type HTML struct {
	Head
	Name      string
	Templates *template.Template

	bp GenericBufferPool
}

// JSONEncoder is the interface for encoding/json.Encoder.
type JSONEncoder interface {
	Encode(v interface{}) error
	SetEscapeHTML(on bool)
	SetIndent(prefix, indent string)
}

// JSON built-in renderer.
type JSON struct {
	Head
	Indent        bool
	UnEscapeHTML  bool
	Prefix        []byte
	StreamingJSON bool
	Encoder       func(w io.Writer) JSONEncoder
}

// JSONP built-in renderer.
type JSONP struct {
	Head
	Indent   bool
	Callback string
}

// Text built-in renderer.
type Text struct {
	Head
}

// XML built-in renderer.
type XML struct {
	Head
	Indent bool
	Prefix []byte
}

// Write outputs the header content.
func (h Head) Write(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

// Render a data response.
func (d Data) Render(w io.Writer, v interface{}) error { _ = "STUB: not implemented"; return nil }

// Render a HTML response.
func (h HTML) Render(w io.Writer, binding interface{}) error { _ = "STUB: not implemented"; return nil }

// If we have a bufferpool, allocate from it

// Render a JSON response.
func (j JSON) Render(w io.Writer, v interface{}) error { _ = "STUB: not implemented"; return nil }

// JSON marshaled fine, write out the result.

// Remove the newline that json.Encode injects when not indenting the output.

func (j JSON) renderStreamingJSON(w io.Writer, v interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Render a JSONP response.
func (j JSONP) Render(w io.Writer, v interface{}) error { _ = "STUB: not implemented"; return nil }

// JSON marshaled fine, write out the result.

// If indenting, append a new line.

// Render a text response.
func (t Text) Render(w io.Writer, v interface{}) error { _ = "STUB: not implemented"; return nil }

// Render an XML response.
func (x XML) Render(w io.Writer, v interface{}) error { _ = "STUB: not implemented"; return nil }

// XML marshaled fine, write out the result.
