package lang

import (
	"fmt"
	"go/ast"
	"html"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var qualifiedIdentRegex = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\b`)

func linkedCodeBlock(cfg *Config, code string, imports map[string]string) string {
	linked := linkCodeReferences(cfg, code, imports)
	return fmt.Sprintf("<pre><code>%s</code></pre>", linked)
}

func linkCodeReferences(cfg *Config, code string, imports map[string]string) string {
	if len(imports) == 0 {
		return html.EscapeString(code)
	}

	matches := qualifiedIdentRegex.FindAllStringSubmatchIndex(code, -1)
	if len(matches) == 0 {
		return html.EscapeString(code)
	}

	var (
		builder strings.Builder
		last    int
	)

	for _, m := range matches {
		alias := code[m[2]:m[3]]
		symbol := code[m[4]:m[5]]

		importPath, ok := imports[alias]
		if !ok {
			continue
		}

		href, ok := cfg.LinkForImportSymbol(importPath, symbol)
		if !ok {
			continue
		}

		builder.WriteString(html.EscapeString(code[last:m[0]]))

		text := code[m[0]:m[1]]
		builder.WriteString(`<a href="`)
		builder.WriteString(html.EscapeString(href))
		builder.WriteString(`">`)
		builder.WriteString(html.EscapeString(text))
		builder.WriteString(`</a>`)

		last = m[1]
	}

	builder.WriteString(html.EscapeString(code[last:]))
	return builder.String()
}

func importsForNode(cfg *Config, node ast.Node) map[string]string {
	if node == nil {
		return nil
	}

	nodePos := cfg.FileSet.Position(node.Pos())

	for _, f := range cfg.Files {
		if f.Pos() <= node.Pos() && node.End() <= f.End() {
			return importsForFile(f)
		}

		if nodePos.Filename != "" {
			filePos := cfg.FileSet.Position(f.Pos())
			if filePos.Filename == nodePos.Filename {
				return importsForFile(f)
			}
		}
	}

	return nil
}

func importsForFile(f *ast.File) map[string]string {
	if f == nil || len(f.Imports) == 0 {
		return nil
	}

	imports := make(map[string]string, len(f.Imports))
	for _, spec := range f.Imports {
		if spec == nil || spec.Path == nil {
			continue
		}

		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil || importPath == "" {
			continue
		}

		if spec.Name != nil {
			name := spec.Name.Name
			if name == "_" || name == "." || name == "" {
				continue
			}

			imports[name] = importPath
			continue
		}

		imports[path.Base(importPath)] = importPath
	}

	if len(imports) == 0 {
		return nil
	}

	return imports
}
