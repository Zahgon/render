package render

import (
	"errors"
	"html/template"
)

var (
	ErrYieldNoLayoutDefined = errors.New("yield called with no layout defined")
	ErrBlockNoLayoutDefined = errors.New("block called with no layout defined")
)

// Included helper functions for use when rendering HTML.
func helperFuncs() template.FuncMap { _ = "STUB: not implemented"; return *new(template.FuncMap) }
