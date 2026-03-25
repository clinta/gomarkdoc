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

func TestConfig_LinkForImportSymbol_sameFile(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		GeneratedPackageFiles: map[string]string{
			"github.com/princjef/gomarkdoc/testData/links": "links/README.md",
		},
		OutputFile: "links/README.md",
	}

	href, ok := cfg.LinkForImportSymbol("github.com/princjef/gomarkdoc/testData/links", "Thing")
	is.True(ok)
	is.Equal(href, "#Thing")
}

func TestConfig_LinkForImportSymbol_packageLinksOverride(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		PackageLinks: map[string]string{
			"github.com/princjef/gomarkdoc/testData/links/dep": "docs/dep/README.md",
		},
		GeneratedPackageFiles: map[string]string{
			"github.com/princjef/gomarkdoc/testData/links/dep": "links/dep/README.md",
		},
		OutputFile: "links/README.md",
	}

	href, ok := cfg.LinkForImportSymbol("github.com/princjef/gomarkdoc/testData/links/dep", "Type")
	is.True(ok)
	is.Equal(href, "../docs/dep/README.md#Type")
}

func TestConfig_LinkForImportSymbol_missingMappingFallback(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		GeneratedPackageFiles: map[string]string{
			"github.com/princjef/gomarkdoc/testData/links/dep": "",
		},
	}

	href, ok := cfg.LinkForImportSymbol("github.com/princjef/gomarkdoc/testData/links/dep", "Type")
	is.True(ok)
	is.Equal(href, "https://pkg.go.dev/github.com/princjef/gomarkdoc/testData/links/dep#Type")
}

func TestConfig_LinkForImportSymbol_unresolvedRelativeImport(t *testing.T) {
	is := is.New(t)

	cfg := &Config{}

	href, ok := cfg.LinkForImportSymbol("./dep", "Type")
	is.True(!ok)
	is.Equal(href, "")
}

func TestLinkCodeReferences(t *testing.T) {
	is := is.New(t)

	cfg := &Config{ModuleVersions: map[string]string{"golang.org/x/crypto": "v0.10.0"}}
	imports := map[string]string{"bcrypt": "golang.org/x/crypto/bcrypt"}

	linked := linkCodeReferences(cfg, "func Cost(v []byte) (int, error) { return bcrypt.Cost(v) }", imports)

	is.True(linked != "")
	is.True(strings.Contains(linked, `<a href="https://pkg.go.dev/golang.org/x/crypto/bcrypt@v0.10.0#Cost">bcrypt.Cost</a>`))
}
