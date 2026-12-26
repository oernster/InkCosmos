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

	"inkcosmos/internal/domain/nebulae"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/infrastructure/packed"
)

// What stops the nebulae being made, besides a picture that may not be used.
var (
	// ErrMaker is a maker's name that is not in what the picture's file says.
	ErrMaker = errors.New("the picture's file does not name its maker so")
	// ErrTwice is a nebula listed twice.
	ErrTwice = errors.New("it is listed twice")
)

// Entry is a nebula as the list names it: File is another file of Wikimedia
// Commons than the article's main picture and Maker the parts of what that file
// says of its maker that name them, with a comma between them; both are empty
// where nothing needs saying.
type Entry struct {
	Name, Article string
	Revision      int64
	Kind          nebulae.Kind
	In            string
	Sentences     []string
	File, Maker   string
}

// ReadList reads the list of nebulae.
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

// NebulaQuality is how closely a picture keeps to the original, of 100.
const NebulaQuality = 85

// Nebulae makes the nebulae from their articles and pictures.
type Nebulae struct {
	Articles     Articles
	Whole, Small freepicture.Maker
}

// All makes every nebula of the list; everything wrong with it is told at once.
func (m Nebulae) All(ctx context.Context, list []Entry) (all []packed.Pictured, files map[string]string, err error) {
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

func (m Nebulae) make(ctx context.Context, e Entry) (packed.Pictured, string, error) {
	fail := func(err error) (packed.Pictured, string, error) { return packed.Pictured{}, "", err }
	says := passage.Passage{Article: e.Article, Revision: e.Revision, Sentences: e.Sentences}
	a, err := held(ctx, m.Articles, article.Topic{Title: e.Article, Picture: e.File}, says)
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
	n := nebulae.Nebula{Key: key(e.Name), Name: e.Name, Kind: e.Kind, In: e.In, Passage: says, Maker: whole.Maker, Licence: whole.Licence}
	return packed.Pictured{Nebula: n, Whole: whole.JPEG, Small: small.JPEG}, whole.File, nil
}

// key names a nebula's files: its name in plain letters and figures.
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

const creditsHead = `# Sources of the nebulae

The words and the photographs of the nebulae built into InkCosmos.
` + "`cmd/packcosmos`" + ` writes this file with them, so the two always agree.
[NOTICE.md](NOTICE.md) has the other sources.

The words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), word for word from
the revision named. The pictures come from Wikimedia Commons, made smaller and
otherwise as they were; the gallery shows the middle of each. Each is linked to
its file there and to its licence. A picture in the public domain has no licence
to link: its file says why it is free.

`

// Credits are the nebulae's words and pictures and who made them, as SOURCES.md
// says it; files are the names on Wikimedia Commons by a nebula's key.
func Credits(all []packed.Pictured, files map[string]string) string {
	var out strings.Builder
	out.WriteString(creditsHead)
	fmt.Fprintf(&out, freepicture.Head, "Nebula")
	for _, n := range all {
		out.WriteString(freepicture.Credit(freepicture.Cell(n.Name), n.Article, n.Revision, files[n.Key], n.Maker, n.Licence))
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
