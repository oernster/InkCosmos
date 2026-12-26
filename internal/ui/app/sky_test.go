package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

func (p drawn) Sky(of application.SkyPage, credit, says string) paint.Drawn {
	name := "sky"
	if of.Rising {
		name = "rising"
	}
	return p.said(p.Painter.Sky(of, credit, says), "%s over %s at %s, %s: %s", name, of.Place.Name, of.Heading.Big, of.Title, says)
}

func (p drawn) Place(of application.PlacePage, says string) paint.Drawn {
	return p.said(p.Painter.Place(of, says), "place %q, %d found, %s%s: %s", of.Typed, len(of.Rows), of.None, of.Now, says)
}

// heard is the network with what each request asks for.
type heard struct {
	*commonkit.Web
	mu  sync.Mutex
	all []string
}

func (h *heard) hear(asks string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.all = append(h.all, asks)
}

func (h *heard) said() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return strings.Join(h.all, "\n")
}

func (h *heard) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	h.hear(fmt.Sprintf("%+v", t))
	return h.Web.Article(ctx, t)
}

func (h *heard) Picture(ctx context.Context, link string) (image.Image, error) {
	h.hear(link)
	return h.Web.Picture(ctx, link)
}

// FR-163, NFR-PRIV-001: no request and no line of the log holds the place, with
// an article read from the sky over it.
func TestThePlaceIsNeverSent(t *testing.T) {
	t.Parallel()
	r := placed(t)
	r.does(paint.Read, 0)
	r.sees("article")
	commonkit.Eventually(t, "the article is fetched", func() bool { return r.holds.Held() == 0 && r.web.Requests() > 0 })
	asked := r.asked.said()
	if asked == "" {
		t.Fatal("no request was heard")
	}
	for _, part := range []string{testkit.Northend, "Oslo", "69.6", "Farlands"} {
		if strings.Contains(asked, part) {
			t.Errorf("a request holds %s: %s", part, asked)
		}
		if r.log.Says(part) {
			t.Errorf("the log holds %s", part)
		}
	}
}

var (
	letterKeys   = layout.Portrait.Place.Keys
	momentKeys   = layout.Portrait.Moment.Keys
	positionKeys = layout.Portrait.Position.Keys
)

// placed is the app with a made-up city for its place, showing the sky there.
func placed(t *testing.T) *rig {
	r := opened(t, application.Sky)
	r.types(letterKeys, "northe")
	r.does(paint.City, 0)
	r.sees("sky over " + testkit.Northend + " at 25 Dec 2026, 10:00")
	return r
}

// FR-160, FR-162, FR-163 and FR-166: the first opening asks for a place; a city
// tapped shows the sky there; forgetting it asks again.
func TestAPlaceIsAskedFor(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Sky)
	r.key(letterKeys, "z", keys.Typing)
	r.sees(`place "z", 0 found, No city has a word starting with z.`)
	r.does(paint.Back, 0)
	r.sees("front")
	r.does(paint.Open, r.tile(application.Sky))
	r.sees(`place "", 0 found`)
	r.types(letterKeys, "brook")
	r.key(letterKeys, "", keys.Space)
	r.sees(`place "brook "`)
	r.key(letterKeys, "", keys.Delete)
	r.sees(`place "brook", 2 found`)
	r.screen.Turn(t, surface.Landscape)
	r.sees(`place "brook", 2 found`)
	r.does(paint.City, 1)
	r.sees("sky over Brook at 25 Dec 2026, 04:00")
	r.does(paint.Place, 0)
	r.sees("Your place: Brook, Nearlands")
	r.does(paint.Back, 0)
	r.sees("sky over Brook")
	r.does(paint.Place, 0)
	r.sees("place")
	r.does(paint.Forget, 0)
	r.sees(`place "", 0 found, : `)
	r.does(paint.Back, 0)
	r.sees("front")
}

// FR-161 and FR-162: a position entered, refused first with what was typed kept.
func TestAPositionIsEntered(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Sky)
	r.does(paint.Position, 0)
	r.sees("pad Enter latitude and longitude [/] in 0")
	r.types(positionKeys, "91")
	r.does(paint.Field, 1)
	r.sees("[91/] in 1")
	r.types(positionKeys, "0.1")
	r.key(positionKeys, "", layout.Swap+1)
	r.sees("[91/0.1] in 1")
	r.key(positionKeys, "", layout.Enter)
	r.sees("[91/0.1] in 1: Latitude up to 90 degrees")
	r.does(paint.Field, 0)
	r.sees("in 0")
	r.key(positionKeys, "", keys.Delete)
	r.sees("[9/0.1] in 0")
	r.key(positionKeys, "", layout.Swap)
	r.sees("[9/0.1] in 0")
	r.key(positionKeys, "", layout.Enter)
	r.sees("sky over 9° S, 0.1° W")
}

// FR-163: a place that cannot be kept is used all the same and the screen says so.
func TestAPlaceThatCannotBeKept(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Sky)
	r.types(letterKeys, "northe")
	r.store.Err = errors.New("the disk is full")
	r.does(paint.City, 0)
	r.sees("Your place: "+testkit.Northend, "could not be saved")
	r.does(paint.Back, 0)
	r.sees("sky over " + testkit.Northend)
}

// FR-164 and FR-165: the arrows, their steps, a moment entered, a body tapped and
// the page of rising and setting.
func TestTheSkyAnswers(t *testing.T) {
	t.Parallel()
	r := placed(t)
	r.does(paint.Move, 1)
	r.sees("25 Dec 2026, 11:00")
	r.does(paint.Stride, int(application.ByDay))
	r.sees("sky")
	r.does(paint.Move, -1)
	r.sees("24 Dec 2026, 11:00")
	r.does(paint.Go, layout.NavFirst)
	r.sees("pad Enter a date and time [////] in 0")
	r.types(momentKeys, "210620271230")
	r.key(momentKeys, "", layout.Enter)
	r.sees("21 Jun 2027, 12:30, Sun")
	r.does(paint.View, 1)
	r.sees("rising over " + testkit.Northend + " at 21 Jun 2027")
	r.does(paint.Orb, int(sky.Jupiter))
	r.sees("sky", "Jupiter")
	r.does(paint.Go, layout.NavFirst)
	r.sees("pad")
	r.key(momentKeys, "", layout.Today)
	r.sees("25 Dec 2026, 10:00")
	r.does(paint.Read, 0)
	r.sees("sky")
}
