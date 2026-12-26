package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// saysSun are the words of the atlas's own that may name the Sun: who Sol is, the
// warning to guard the eyes and the shortest form of the first.
var saysSun = []string{
	"Sol is the star we call the Sun. The articles and the words taken from them call it the Sun.",
	" (the Sun)", "To Sol, the Sun", "Never look at the Sun without proper eclipse glasses.",
}

// FR-014: the atlas's own words call our star Sol.
func TestOurStarIsCalledSol(t *testing.T) {
	t.Parallel()
	sun := regexp.MustCompile(`\bSuns?\b`)
	found := 0
	err := filepath.WalkDir(filepath.Join("..", "..", "internal"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			words, ok := n.(*ast.BasicLit)
			if !ok || words.Kind != token.STRING || !sun.MatchString(words.Value) {
				return true
			}
			if said := strings.Trim(words.Value, "\"`"); slices.Contains(saysSun, said) {
				found++
			} else {
				t.Errorf("%s says %s", path, words.Value)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found != len(saysSun) {
		t.Errorf("%d of the %d places that may name the Sun do", found, len(saysSun))
	}
}
