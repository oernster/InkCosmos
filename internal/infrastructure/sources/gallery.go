package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"strings"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/infrastructure/packed"
)

// What stops an album being made, besides a picture that may not be used.
var (
	// ErrMaker is a maker's name that is not in what the picture's file says.
	ErrMaker = errors.New("the picture's file does not name its maker so")
	// ErrTwice is a photograph listed twice.
	ErrTwice = errors.New("it is listed twice")
)

// Entry is a photograph as its list names it: File is another file of Wikimedia
// Commons than the article's main picture and Maker the parts of what that file
// says of its maker that name them, with a comma between them; both are empty
// where nothing needs saying.
type Entry struct {
	Name, Article string
	Revision      int64
	Kind, In      string
	Sentences     []string
	File, Maker   string
}

// ReadList reads the list of an album.
func ReadList(file []byte) (out []Entry, err error) {
	err = json.Unmarshal(file, &out)
	return out, err
}

// The largest a picture is kept and the shape of the one in the gallery: that
// of the larger of its two layouts' places. Commons makes no copy wider.
var (
	WholeRoom = image.Pt(1280, 1600)
	SmallRoom = image.Pt(504, 432)
)

// PictureQuality is how closely a picture keeps to the original, of 100.
const PictureQuality = 85

// Album makes the photographs of an album from their articles and pictures.
type Album struct {
	Of           packed.Album
	Articles     wikipedia.Revisions
	Whole, Small freepicture.Maker
}

// All makes every photograph of the list; everything wrong with it is told at once.
func (m Album) All(ctx context.Context, list []Entry) (all []packed.Pictured, files map[string]string, err error) {
	var faults []error
	files = map[string]string{}
	for _, e := range list {
		n, file, err := m.make(ctx, e)
		if _, twice := files[n.Key]; err == nil && twice {
			err = ErrTwice
		}
		if err != nil {
			faults = append(faults, fmt.Errorf("%s: %w", e.Name, err))
			continue
		}
		all, files[n.Key] = append(all, n), file
	}
	return all, files, errors.Join(faults...)
}

func (m Album) make(ctx context.Context, e Entry) (packed.Pictured, string, error) {
	fail := func(err error) (packed.Pictured, string, error) { return packed.Pictured{}, "", err }
	says := passage.Passage{Article: e.Article, Revision: e.Revision, Sentences: e.Sentences}
	a, err := wikipedia.Held(ctx, m.Articles, article.Topic{Title: e.Article, Picture: e.File}, says)
	if err != nil {
		return fail(err)
	}
	p := a.Main
	if e.Maker != "" {
		if !names(p.Author, e.Maker) {
			return fail(fmt.Errorf("%w: %q, not %q", ErrMaker, p.Author, e.Maker))
		}
		p.Author = e.Maker
	}
	whole, err := m.Whole.Make(ctx, p)
	if err != nil {
		return fail(err)
	}
	small, err := m.Small.Make(ctx, p)
	if err != nil {
		return fail(err)
	}
	n := gallery.Photograph{Key: m.Of.Key(key(e.Name)), Name: e.Name, Kind: e.Kind, In: e.In, Passage: says, Maker: whole.Maker, Licence: whole.Licence}
	if _, err := gallery.New(m.Of.Sorts, []gallery.Photograph{n}); err != nil {
		return fail(err)
	}
	return packed.Pictured{Photograph: n, Whole: whole.JPEG, Small: small.JPEG}, whole.File, nil
}

// key names a photograph's files: its name in plain letters and figures.
func key(name string) string {
	return strings.Join(strings.FieldsFunc(letters.Fold(name), func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }), "-")
}

// AtMost is within, save that a picture smaller than its room stays as it is.
func AtMost(within func(image.Image, image.Point) image.Image) func(image.Image, image.Point) image.Image {
	return func(img image.Image, room image.Point) image.Image {
		if size := img.Bounds().Size(); size.X <= room.X && size.Y <= room.Y {
			return img
		}
		return within(img, room)
	}
}

const creditsHead = `# Sources of the photographs

The words and the photographs of the nebulae and of the galaxies built into
InkCosmos, with those of the quasars and the black holes at their middles.
` + "`cmd/packcosmos`" + ` writes this file with them, so the two always agree.
[NOTICE.md](NOTICE.md) has the other sources.

The words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), word for word from
the revision named. The pictures come from Wikimedia Commons, made smaller and
otherwise as they were; a gallery shows the middle of each. Each is linked to
its file there and to its licence. A picture in the public domain has no licence
to link: its file says why it is free.

`

// Credited is an album made: Title is what SOURCES.md calls it, One what it calls
// each of its photographs and Files their names on Wikimedia Commons by their key.
type Credited struct {
	Title, One string
	All        []packed.Pictured
	Files      map[string]string
}

// Credits are the words and pictures of some albums and who made them, as
// SOURCES.md says it.
func Credits(albums ...Credited) string {
	var out strings.Builder
	out.WriteString(creditsHead)
	for i, a := range albums {
		if i > 0 {
			out.WriteString("\n")
		}
		fmt.Fprintf(&out, "## %s\n\n", a.Title)
		fmt.Fprintf(&out, freepicture.Head, a.One)
		for _, n := range a.All {
			out.WriteString(freepicture.Credit(freepicture.Cell(n.Name), n.Article, n.Revision, a.Files[n.Key], n.Maker, n.Licence))
		}
	}
	return out.String()
}

// names reports that author holds each of the makers, whatever its capitals.
func names(author, makers string) bool {
	author = strings.ToLower(author)
	for maker := range strings.SplitSeq(strings.ToLower(makers), ", ") {
		if !strings.Contains(author, maker) {
			return false
		}
	}
	return true
}
