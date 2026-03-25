package lang

import (
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestConfig_LinkForImportSymbol_external(t *testing.T) {
	is := is.New(t)

	cfg := &Config{ModuleVersions: map[string]string{"golang.org/x/crypto": "v0.10.0"}}

	href, ok := cfg.LinkForImportSymbol("golang.org/x/crypto/bcrypt", "Cost")
	is.True(ok)
	is.Equal(href, "https://pkg.go.dev/golang.org/x/crypto/bcrypt@v0.10.0#Cost")
}

func TestConfig_LinkForImportSymbol_internalRelative(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		GeneratedPackageFiles: map[string]string{
			"github.com/princjef/gomarkdoc/testData/nested/inner": "nested/inner/README.md",
		},
		OutputFile: "nested/README.md",
	}

	href, ok := cfg.LinkForImportSymbol("github.com/princjef/gomarkdoc/testData/nested/inner", "Child")
	is.True(ok)
	is.Equal(href, "inner/README.md#Child")
}

func TestLinkCodeReferences(t *testing.T) {
	is := is.New(t)

	cfg := &Config{ModuleVersions: map[string]string{"golang.org/x/crypto": "v0.10.0"}}
	imports := map[string]string{"bcrypt": "golang.org/x/crypto/bcrypt"}

	linked := linkCodeReferences(cfg, "func Cost(v []byte) (int, error) { return bcrypt.Cost(v) }", imports)

	is.True(linked != "")
	is.True(strings.Contains(linked, `<a href="https://pkg.go.dev/golang.org/x/crypto/bcrypt@v0.10.0#Cost">bcrypt.Cost</a>`))
}
