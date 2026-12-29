package look

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/ui/canvas"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// drawn is a board after some moves at the size it has on a game's page.
func drawn(t *testing.T, a *Art, look application.Look, s four.Size, moves string) (*image.RGBA, Placed) {
	t.Helper()
	columns, err := four.Read(moves)
	if err != nil {
		t.Fatal(err)
	}
	b, err := four.Played(s, columns)
	if err != nil {
		t.Fatal(err)
	}
	size := Extent(s, Full(s))
	c := canvas.NewWhite(a.fonts, size.X, size.Y)
	at := Placed{Size: s, Cell: Full(s)}
	a.Board(c, at, look, Shown{Board: b, Ghost: -1})
	return c.Img, at
}

// grey is the middle one of the grey values over the middle half of a cell, which a mark does not move.
func grey(img *image.RGBA, b Placed, c four.Cell) int {
	m, r := b.Middle(c), float64(b.Cell)/4
	var all []int
	for y := int(m[1] - r); y < int(m[1]+r); y++ {
		for x := int(m[0] - r); x < int(m[0]+r); x++ {
			all = append(all, int(color.GrayModel.Convert(img.RGBAAt(x, y)).(color.Gray).Y))
		}
	}
	slices.Sort(all)
	return all[len(all)/2]
}

// FR-111, with FR-112's every size in every look.
func TestToldApartWithoutColour(t *testing.T) {
	t.Parallel()
	const apart = 50
	a, err := New(fonts(t))
	if err != nil {
		t.Fatal(err)
	}
	for l := range application.Looks {
		for _, s := range four.Sizes {
			img, b := drawn(t, a, l, s, "12")
			first, second, empty := grey(img, b, four.Cell{}), grey(img, b, four.Cell{Column: 1}), grey(img, b, four.Cell{Column: 2})
			for _, d := range []int{first - second, first - empty, second - empty} {
				if max(d, -d) < apart {
					t.Errorf("look %d on %s: greys %d, %d and %d", l, s.Name(), first, second, empty)
				}
			}
		}
	}
}

// FR-113: a picture that is missing or damaged leaves a look that needs none.
func TestAPictureThatIsMissing(t *testing.T) {
	t.Parallel()
	f := fonts(t)
	whole, err := New(f)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := drawn(t, whole, application.HighContrast, four.Standard, "4435")
	good := fstest.MapFS{}
	files, err := fs.Glob(art, "art/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := art.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		good[name] = &fstest.MapFile{Data: data}
	}
	for name, harm := range map[string]func(fstest.MapFS){
		"teal.png": func(m fstest.MapFS) { delete(m, "art/teal.png") },
		"7x6.jpg":  func(m fstest.MapFS) { m["art/7x6.jpg"] = &fstest.MapFile{Data: []byte("no picture")} },
	} {
		harmed := fstest.MapFS{}
		for k, v := range good {
			harmed[k] = v
		}
		harm(harmed)
		a, err := from(f, harmed)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v does not name it", name, err)
		}
		if got, _ := drawn(t, a, application.Walnut, four.Standard, "4435"); !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("without %s the board is not the high contrast one", name)
		}
	}
}

// FR-115: SOURCES.md has every picture with its checksum.
func TestEveryPictureHasItsMaker(t *testing.T) {
	t.Parallel()
	told, err := os.ReadFile(filepath.Join("..", "..", "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := art.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := art.ReadFile("art/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if row := fmt.Sprintf("| `%s` | `%x` |", f.Name(), sha256.Sum256(data)); !strings.Contains(string(told), row) {
			t.Errorf("SOURCES.md lacks %s", row)
		}
	}
}
