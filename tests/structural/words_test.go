package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/archtest"
)

var (
	// trade matches the names the game is sold under, however they are spaced.
	trade   = regexp.MustCompile(`(?i)connect[\s._-]{0,3}(?:4|four)|vier[\s._-]?gewinnt|puissance[\s._-]?4|plot[\s._-]four`)
	address = regexp.MustCompile(`https?://\S+`)
	// claims are words that say an ending is certain.
	claims = regexp.MustCompile(`(?i)\b(?:proven|proved|solved|proof)\b`)
	// told are the kinds of file whose words are read; of any other only its name is.
	told = []string{"", ".go", ".md", ".json", ".html", ".css", ".txt", ".svg", ".xml", ".ps1", ".sh", ".py", ".mod"}
)

// rules is the one file that may hold a trade name, inside the address of a source (FR-011).
const rules = "RULES.md"

// traded are the files that name the game as it is sold.
func traded(root fs.FS) (out []string, err error) {
	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "build" {
				return fs.SkipDir
			}
			return nil
		}
		text := ""
		if slices.Contains(told, filepath.Ext(path)) {
			body, err := fs.ReadFile(root, path)
			if err != nil {
				return err
			}
			if text = string(body); path == rules {
				text = address.ReplaceAllString(text, "")
			}
		}
		if trade.MatchString(path) || trade.MatchString(text) {
			out = append(out, path)
		}
		return nil
	})
	return out, err
}

// claiming are the texts of Go files that say an ending is certain: what a reader of the screen could be told.
func claiming(root fs.FS) (out []string, err error) {
	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, body, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && claims.MatchString(l.Value) {
				out = append(out, path+": "+l.Value)
			}
			return true
		})
		return nil
	})
	return out, err
}

func clean(t *testing.T, root fs.FS, of func(fs.FS) ([]string, error)) {
	t.Helper()
	found, err := of(root)
	if err != nil || len(found) != 0 {
		t.Errorf("found %q, %v", found, err)
	}
}

// FR-011.
func TestNoTradeName(t *testing.T) {
	t.Parallel()
	clean(t, os.DirFS(filepath.Join("..", "..")), traded)
}

// NFR-PROOF-001: no text of the app claims a proof, since nothing it shows has one yet.
func TestOneSourceOfProven(t *testing.T) {
	t.Parallel()
	clean(t, os.DirFS(filepath.Join("..", "..", "internal")), claiming)
}

// NFR-NET-001.
func TestNoNetwork(t *testing.T) {
	t.Parallel()
	archtest.Offline(t, filepath.Join("..", ".."), "./cmd/inkfour")
}

// Each guard finds what is planted for it.
func TestTheGuardsBite(t *testing.T) {
	t.Parallel()
	sold := "Connect" + " 4"
	for name, c := range map[string]struct {
		of   func(fs.FS) ([]string, error)
		path string
		text string
		want int
	}{
		"a trade name":            {traded, "README.md", "Like " + sold + ".", 1},
		"a file named so":         {traded, "docs/connect" + "-four.png", "", 1},
		"one inside an address":   {traded, rules, "<https://example.com/connect" + "-four/>", 0},
		"one beside the address":  {traded, rules, sold + " <https://example.com/>", 1},
		"an address elsewhere":    {traded, "README.md", "https://example.com/connect" + "4", 1},
		"a claim in a text":       {claiming, "a.go", "package a\nconst s = \"A proven win.\"\n", 1},
		"the word in the comment": {claiming, "a.go", "// proven\npackage a\n", 0},
	} {
		dir := t.TempDir()
		at := filepath.Join(dir, filepath.FromSlash(c.path))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(c.text), 0o644); err != nil {
			t.Fatal(err)
		}
		if found, err := c.of(os.DirFS(dir)); err != nil || len(found) != c.want {
			t.Errorf("%s: %q, %v", name, found, err)
		}
	}
}
