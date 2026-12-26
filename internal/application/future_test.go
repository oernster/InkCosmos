package application_test

import (
	"testing"

	. "inkcosmos/internal/application"
)

// FR-140 and FR-141: the far future opens on the first thing to come, with the
// model's universe at the time.
func TestTheFarFuture(t *testing.T) {
	t.Parallel()
	d := on(Future)
	p := d.Future()
	same(t, "what is first", p.Title, "The Earth's oceans boil away")
	same(t, "when", p.In, "in 1 billion years")
	same(t, "the kind", p.Kind, "Modelled")
	same(t, "the figures", values(p.Facts), "Size: 1.07 × today's; Temperature: 2.55 K")
	same(t, "the note", p.Note, "The size and temperature assume that dark energy stays as it is.")
	same(t, "the doubt", p.Doubt, "")
	same(t, "the article", d.Article(), p.Title+" (made up)")
	if len(p.Rows) != 10 || !p.Rows[0].On || p.Rows[1].On || p.Words == "" || p.Earlier || !p.Later {
		t.Errorf("the page is %+v", p)
	}
	d.Move(-1)
	same(t, "before the first", d.Future().Title, p.Title)

	const redGiant, protons, last = 2, 7, 9
	d.Look(redGiant)
	same(t, "the Sun as a red giant", d.Future().Kind, "Modelled")
	d.Move(protons - redGiant)
	p = d.Future()
	same(t, "the kind", p.Kind, "Hypothetical")
	same(t, "when", p.In, "no sooner than 10³⁴ years")
	same(t, "the row", p.Rows[protons], ComingRow{When: "over 10³⁴", Name: "Protons may decay", On: true})
	same(t, "the doubt", p.Doubt, "Hypothetical: no one has seen this happen. It follows from a theory not confirmed.")
	same(t, "the note", p.Note, "No size or temperature is shown this far ahead.")
	if len(p.Facts) != 0 {
		t.Errorf("figures are given: %v", p.Facts)
	}
	d.Keep()
	d.Look(last)
	d.Move(1)
	if p = d.Future(); p.Later || !p.Rows[last].On {
		t.Error("there is something after the last")
	}
	d.Return(0)
	same(t, "the bookmark", d.Future().Title, "Protons may decay")
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Protons may decay")
}

// FR-140: the two bands hold each thing to come once, in order, within their
// ages.
func TestTheBandsAhead(t *testing.T) {
	t.Parallel()
	bands := on(Future).Future().Bands
	next := 0
	for _, b := range bands {
		along := 0.0
		for _, m := range b.Marks {
			if m.At != next || m.Along <= along || m.Along > 1 {
				t.Errorf("%s: %+v after %v", b.Title, m, along)
			}
			next, along = m.At+1, m.Along
		}
		at := 0.0
		for _, a := range b.Ages {
			if a.From != at {
				t.Errorf("%s: an age starts at %v, not %v", b.Title, a.From, at)
			}
			at = a.To
		}
		same(t, "where the ages end", at, 1)
	}
	same(t, "how many are marked", next, 10)
	same(t, "an age with no room for its name", bands[0].Ages[1].Name, "")
	same(t, "its place among them", bands[0].Ages[1].At, 1)
	same(t, "the last year", bands[1].Ticks[4], Tick{Name: "10¹⁰⁰", At: 1})
}
