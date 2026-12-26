package packed

import (
	"errors"
	"math"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/testkit"
)

// FR-120: the galaxies built in are those near enough to be on the map, every one inside
// its strip, with the thanks their survey asks for.
func TestTheSurveyBuiltIn(t *testing.T) {
	t.Parallel()
	d, model := loaded(t), cosmos.New()
	const measured = 2140653
	drawn := []int{40106, 35278}
	if d.Survey.Measured != measured || !strings.Contains(d.Survey.Thanks, "Tohono O'odham Nation") {
		t.Errorf("%d measured, with thanks of %d letters", d.Survey.Measured, len(d.Survey.Thanks))
	}
	for i, strip := range d.Survey.Strips {
		if len(strip) != drawn[i] {
			t.Errorf("%d galaxies in strip %d, not %d", len(strip), i, drawn[i])
		}
		for _, dot := range strip {
			if away := model.Away(dot.Redshift); math.Abs(dot.Turn) > galaxies.Half || away <= 0 || away > galaxies.Strips[i].Out*(1+1e-4) {
				t.Fatalf("%+v is %v light years away in strip %d", dot, away, i)
			}
		}
	}
}

// What is written is read back as near as it is kept; a damaged file is refused.
func TestWritingTheSurvey(t *testing.T) {
	t.Parallel()
	want := testkit.Surveyed()
	raw, err := EncodeSurvey(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeSurvey(raw)
	if err != nil || got.Measured != want.Measured || got.Thanks != want.Thanks || len(got.Strips) != len(want.Strips) {
		t.Fatalf("read back %+v: %v", got, err)
	}
	for i, strip := range want.Strips {
		if len(got.Strips[i]) != len(strip) {
			t.Fatalf("%d of %d galaxies read back", len(got.Strips[i]), len(strip))
		}
		for _, dot := range strip {
			near := false
			for _, back := range got.Strips[i] {
				near = near || back.Sort == dot.Sort && math.Abs(back.Turn-dot.Turn) < 1/turnParts && math.Abs(back.Redshift-dot.Redshift) < 1./redshiftParts
			}
			if !near {
				t.Errorf("%+v is not read back", dot)
			}
		}
	}
	if _, err := DecodeSurvey([]byte("nonsense")); !errors.Is(err, packing.ErrFormat) {
		t.Errorf("nonsense: %v", err)
	}
	want.Strips = make([][]galaxies.Dot, len(want.Strips))
	raw, err = EncodeSurvey(want)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeSurvey(raw); !errors.Is(err, packing.ErrFormat) {
		t.Errorf("empty strips: %v", err)
	}
	var w packing.Writer
	w.Count(1)
	w.Text("")
	w.Count(2)
	for range 2 {
		w.Count(int(2 * galaxies.Half * turnParts))
	}
	if raw, err = w.Packed(surveyMagic); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeSurvey(raw); !errors.Is(err, packing.ErrFormat) {
		t.Errorf("a galaxy outside its strip: %v", err)
	}
}
