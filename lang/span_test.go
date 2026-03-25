package lang

import (
	"go/doc/comment"
	"testing"

	"github.com/matryer/is"
	"github.com/princjef/gomarkdoc/logger"
)

func TestParseSpans_versionedExternalModuleLink(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		Log: logger.New(logger.ErrorLevel),
		ModuleVersions: map[string]string{
			"golang.org/x/crypto": "v0.10.0",
		},
	}

	spans := ParseSpans(cfg, []comment.Text{
		&comment.DocLink{
			ImportPath: "golang.org/x/crypto/bcrypt",
			Name:       "Cost",
			Text:       []comment.Text{comment.Plain("bcrypt.Cost")},
		},
	})

	is.Equal(len(spans), 1)
	is.Equal(spans[0].Kind(), LinkSpan)
	is.Equal(spans[0].URL(), "https://pkg.go.dev/golang.org/x/crypto/bcrypt@v0.10.0#Cost")
}

func TestParseSpans_versionedStandardLibraryLinkWithToolchain(t *testing.T) {
	is := is.New(t)

	cfg := &Config{
		Log:       logger.New(logger.ErrorLevel),
		Toolchain: "go1.22.3",
	}

	spans := ParseSpans(cfg, []comment.Text{
		&comment.DocLink{
			ImportPath: "net/http",
			Name:       "Client",
			Text:       []comment.Text{comment.Plain("http.Client")},
		},
	})

	is.Equal(len(spans), 1)
	is.Equal(spans[0].Kind(), LinkSpan)
	is.Equal(spans[0].URL(), "https://pkg.go.dev/net/http@go1.22.3#Client")
}

func TestParseSpans_unversionedStandardLibraryLinkWithoutToolchain(t *testing.T) {
	is := is.New(t)

	cfg := &Config{Log: logger.New(logger.ErrorLevel)}

	spans := ParseSpans(cfg, []comment.Text{
		&comment.DocLink{
			ImportPath: "math/rand",
			Text:       []comment.Text{comment.Plain("math/rand")},
		},
	})

	is.Equal(len(spans), 1)
	is.Equal(spans[0].Kind(), LinkSpan)
	is.Equal(spans[0].URL(), "https://pkg.go.dev/math/rand/")
}
