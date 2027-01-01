package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// An operation is a pure function of its inputs (C-1, P-4). Thus the source of the package imports only
// these packages: no clock, no random source, no environment, no file, no network and no process. The
// vazhi core is the one other dependency (constitution, principle 14), and only router.go imports it.
func TestImports(t *testing.T) {
	const router = "github.com/mohanraj00/vazhi/core"
	permitted := map[string]bool{"crypto/hmac": true, "crypto/sha256": true, "encoding/base64": true, "encoding/hex": true, "errors": true,
		"slices": true, "unicode": true, "unicode/utf8": true}
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		source, err := parser.ParseFile(token.NewFileSet(), file.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range source.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if path == router && file.Name() == "router.go" {
				continue
			}
			if !permitted[path] {
				t.Errorf("%s imports %s", file.Name(), path)
			}
		}
	}
}

// An internal fault is not a refusal (X-5). A fault of the core is a panic that ends the call with no result.
// Thus the source of the package does not use recover, which can change a panic into a result.
func TestNoRecover(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		source, err := parser.ParseFile(token.NewFileSet(), file.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(source, func(node ast.Node) bool {
			if name, ok := node.(*ast.Ident); ok && name.Name == "recover" {
				t.Errorf("%s uses recover", file.Name())
			}
			return true
		})
	}
}
