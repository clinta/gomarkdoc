package links

import (
	"io"

	"github.com/princjef/gomarkdoc/testData/links/dep"
)

// Thing links package symbols in struct fields.
type Thing struct {
	Reader io.Reader
	Dep    dep.Type
}

// Use links package symbols in function signatures.
func Use(d dep.Type, r io.Reader) dep.Type {
	_ = r
	return d
}
