package sources

import (
	"context"
	"errors"
	"fmt"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/infrastructure/packed"
)

// What stops the atlas being made.
var (
	// ErrFar is a planet kept too far from where its source has it.
	ErrFar = errors.New("a planet is kept too far from its source")
	// ErrArticle is a passage recorded under another article's revision.
	ErrArticle = errors.New("the revision is another article's")
)

const (
	// furthest is how far a planet may be kept from where its source has it
	// (NFR-ACCURATE-001), in kilometres.
	furthest = 100
	// each is how many places of each planet the test of the packed positions
	// has to go by.
	each = 200
)

// Positions are the planets' places and the Moon's fitted from an ephemeris with
// how far each strays from it at worst, in kilometres, the Moon's last.
type Positions struct {
	Series [planets.Bodies]planets.Series
	Moon   planets.Series
	Worst  [planets.Bodies + 1]float64
}

// Fit fits every planet's place, refusing one that strays too far.
func (e Ephemeris) Fit() (Positions, error) {
	var out Positions
	for b := range planets.Bodies {
		var err error
		if out.Series[b], err = e.Series(b); err != nil {
			return out, err
		}
		if out.Worst[b], err = e.Worst(b, out.Series[b]); err != nil {
			return out, err
		}
		if out.Worst[b] > furthest {
			return out, fmt.Errorf("%w: %s by %.0f km, more than %d", ErrFar, b, out.Worst[b], furthest)
		}
	}
	var err error
	if out.Moon, err = planets.Fit(Days, moonly, e.Moon); err != nil {
		return out, err
	}
	worst, err := strays(out.Moon, e.Moon)
	if err == nil && worst > furthest {
		err = fmt.Errorf("%w: the Moon by %.0f km, more than %d", ErrFar, worst, furthest)
	}
	out.Worst[packed.TheMoon] = worst
	return out, err
}

// References are where the source has each planet and the Moon at moments spread
// over the years held.
func (e Ephemeris) References() ([]packed.Reference, error) {
	var out []packed.Reference
	for b := range planets.Bodies + 1 {
		for i := range each {
			day := Days * float64(i) / each
			at, err := e.Moon(day)
			if b != packed.TheMoon {
				at, err = e.Place(b, day)
			}
			if err != nil {
				return nil, err
			}
			out = append(out, packed.Reference{Body: b, Day: day, At: at})
		}
	}
	return out, nil
}

// Articles reads an article at a revision.
type Articles interface {
	At(ctx context.Context, t article.Topic, revision int64) (article.Article, error)
}

// Pinned reads articles at one revision.
type Pinned struct {
	Articles
	Revision int64
}

// Article is the article at the revision.
func (p Pinned) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	return p.At(ctx, t, p.Revision)
}

// Check holds every sentence of some passages to its article's revision
// (FR-011); it answers every fault there is.
func Check(ctx context.Context, from Articles, of ...map[string]passage.Passage) (faults error) {
	for _, about := range of {
		for key, p := range about {
			if _, err := held(ctx, from, article.Topic{Title: p.Article}, p); err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			}
		}
	}
	return faults
}

// held is the article of t at p's revision, which must be p's own and hold every
// sentence of it.
func held(ctx context.Context, from Articles, t article.Topic, p passage.Passage) (article.Article, error) {
	a, err := from.At(ctx, t, p.Revision)
	if err != nil {
		return a, err
	}
	if a.Name != p.Article {
		return a, fmt.Errorf("%w: %d is of %q, not %q", ErrArticle, p.Revision, a.Name, p.Article)
	}
	return a, wikipedia.Holds(a, p.Sentences)
}
