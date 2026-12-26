package sources

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/infrastructure/packed"
)

// shelf holds articles by revision.
type shelf map[int64]article.Article

func (s shelf) At(_ context.Context, _ article.Topic, revision int64) (article.Article, error) {
	a, ok := s[revision]
	if !ok {
		return a, errors.New("no such revision")
	}
	return a, nil
}

// drawn answers every address with a small picture.
type drawn struct{}

func (drawn) Picture(context.Context, string) (image.Image, error) {
	return image.NewGray(image.Rect(0, 0, 40, 30)), nil
}

const theList = `[{"Name": "Kettle Nebula", "Article": "Kettle", "Revision": 7, "Kind": "Dark nebula", "In": "Orion",
  "Sentences": ["It is dark."], "Maker": "Somebody"}]`

// albumMaker makes nebulae of an article whose picture is under licence.
func albumMaker(licence string) Album {
	at := shelf{7: {Name: "Kettle", Parts: []article.Part{{Text: "It is dark."}}, Main: article.Picture{
		Name: "Kettle.jpg", Link: "https://example.com/k.jpg", Author: "Photograph by Somebody", Licence: licence, Width: 40, Height: 30,
	}}}
	as := func(room image.Point) freepicture.Maker {
		same := func(img image.Image, _ image.Point) image.Image { return img }
		return freepicture.Maker{Images: drawn{}, Room: room, Within: same, Quality: PictureQuality}
	}
	return Album{Of: packed.Nebulae, Articles: at, Whole: as(WholeRoom), Small: as(SmallRoom)}
}

// FR-112 and FR-115: a nebula has its article's words, both its pictures and
// their maker, who is credited in SOURCES.md.
func TestMakingANebula(t *testing.T) {
	t.Parallel()
	list, err := ReadList([]byte(theList))
	if err != nil {
		t.Fatal(err)
	}
	all, files, err := albumMaker("CC BY 4.0").All(t.Context(), list)
	if err != nil || len(all) != 1 {
		t.Fatalf("made %d: %v", len(all), err)
	}
	n := all[0]
	if n.Key != "kettle-nebula" || n.Kind != "Dark nebula" || n.Maker != "Somebody" || n.Licence != "CC BY 4.0" || len(n.Whole) == 0 || len(n.Small) == 0 {
		t.Errorf("made %+v", n.Photograph)
	}
	said := Credits(Credited{"The nebulae", "Nebula", all, files}, Credited{"The galaxies", "Galaxy", nil, nil})
	for _, want := range []string{"## The nebulae", "## The galaxies", "| Kettle Nebula |", "oldid=7", "File:Kettle.jpg", "| Somebody |", "licenses/by/4.0/"} {
		if !strings.Contains(said, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
}

// FR-115: what may not be passed on, is wrongly credited, is not in its article
// or is listed twice stops an album being made; every fault is told.
func TestPhotographsThatAreNotMade(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		licence string
		change  func(*Entry)
		want    error
	}{
		"closed":       {"CC BY-NC 4.0", func(*Entry) {}, freepicture.ErrPicture},
		"no such kind": {"CC0", func(e *Entry) { e.Kind = "Cheese" }, gallery.ErrKind},
		"no such name": {"CC0", func(e *Entry) { e.Maker = "Nobody" }, ErrMaker},
		"other words":  {"CC0", func(e *Entry) { e.Sentences = []string{"It is bright."} }, wikipedia.ErrSentence},
	} {
		list, _ := ReadList([]byte(theList))
		c.change(&list[0])
		if all, _, err := albumMaker(c.licence).All(t.Context(), list); !errors.Is(err, c.want) || len(all) != 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	list, _ := ReadList([]byte(theList))
	if _, _, err := albumMaker("CC0").All(t.Context(), append(list, list[0])); !errors.Is(err, ErrTwice) {
		t.Errorf("listed twice: %v", err)
	}
	if _, err := ReadList([]byte("nonsense")); err == nil {
		t.Error("nonsense is a list")
	}
}

// A picture smaller than its room is not made larger.
func TestAtMost(t *testing.T) {
	t.Parallel()
	small := image.NewGray(image.Rect(0, 0, 1, 1))
	kept := AtMost(func(image.Image, image.Point) image.Image { return small })
	for name, c := range map[string]struct {
		size  image.Point
		alone bool
	}{"fits": {image.Pt(10, 10), true}, "too wide": {image.Pt(11, 5), false}, "too tall": {image.Pt(5, 11), false}} {
		img := image.NewGray(image.Rectangle{Max: c.size})
		if got := kept(img, image.Pt(10, 10)); (got == image.Image(img)) != c.alone {
			t.Errorf("%s: left alone %v", name, !c.alone)
		}
	}
}

// FR-115: several makers are credited together only when the file names each.
func TestSeveralMakers(t *testing.T) {
	t.Parallel()
	const file = "Image: A Space Agency (https://example.com), Another Institute"
	for makers, want := range map[string]bool{"A space agency, Another Institute": true, "A Space Agency, Nobody": false, "Another Institute": true} {
		if got := names(file, makers); got != want {
			t.Errorf("%s: %v", makers, got)
		}
	}
}
