package host

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The host writes no data of a user to a log or to telemetry (M-8). Thus the source of the package imports only
// these packages: no log, no file, no network and no process. It also does not print.
func TestImports(t *testing.T) {
	permitted := map[string]bool{"bytes": true, "cmp": true, "context": true, "crypto/rand": true, "encoding/json": true, "errors": true,
		"fmt": true, "maps": true, "slices": true, "strconv": true, "sync": true, "time": true, "unicode/utf8": true,
		"github.com/mohanraj00/ottam/core": true, "github.com/mohanraj00/vazhi/core": true}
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
		for _, spec := range source.Imports {
			if path, _ := strconv.Unquote(spec.Path.Value); !permitted[path] {
				t.Errorf("%s imports %s", file.Name(), path)
			}
		}
		ast.Inspect(source, func(node ast.Node) bool {
			if name, ok := node.(*ast.Ident); ok && (strings.HasPrefix(strings.ToLower(name.Name), "print") || strings.HasPrefix(name.Name, "Fprint")) {
				t.Errorf("%s uses %s", file.Name(), name.Name)
			}
			return true
		})
	}
}
