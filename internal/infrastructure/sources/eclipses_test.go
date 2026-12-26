package sources

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/planets"
)

// Made-up rows in the form of NASA's tables.
const (
	sunFigures  = "<pre>\n<a href='x'>09001</a>  2027 Jan 10  10:07:50     72    334  136   T   nn   0.1421  1.0790  25.5N  33.2E  82 258  06m23s\n09002  2027 Feb 01  00:00:30     72    340  130   P   t-   1.2000  0.5000  63.7N  1.6E  0\n</pre>"
	moonFigures = "09101  2027 Mar 03  05:01:12     72    334  133   T   a-   -0.2000  2.5000  1.5000  300.5  200.0  60.0  1N  2W\n09102  2027 Apr 03  05:01:12     72    334  133   N   a-   1.4000  0.8000  -0.2000  180.0    -      -    1N  2W\n"
	sunRegions  = "<table><tr><th>Date</th></tr><tr><td><a>2027 Jan 10</a></td><td>T</td><td>n Africa, Mid East [Total: Libia, S. America]</td></tr><tr><td>2027 Feb 01</td><td>se Asia, w Indian</td></tr><tr><td>Notes</td><td>.</td></tr></table>"
	moonRegions = "<tr><td>2027 Mar 03</td><td>Americas</td></tr><tr><td>2027 Apr 03</td><td></td></tr>"
)

func tables(body eclipses.Body, figures, regions string) Tables {
	return Tables{Body: body, Centuries: [][]byte{[]byte(figures)}, Decades: [][]byte{[]byte(regions)}}
}

// FR-180 and FR-181: a row's figures and its parts of the world, its time put
// back from the tables' clock to universal time.
func TestReadingEclipses(t *testing.T) {
	t.Parallel()
	all, err := ReadEclipses(tables(eclipses.Sun, sunFigures, sunRegions), tables(eclipses.Moon, moonFigures, moonRegions))
	if err != nil {
		t.Fatal(err)
	}
	want := []eclipses.Eclipse{
		{
			Body: eclipses.Sun, Kind: eclipses.Total, Date: planets.Date{Year: 2027, Month: 1, Day: 10}, Second: 10*3600 + 6*60 + 38, Gamma: 0.1421, Size: 1.079, Longest: 383,
			Seen: "northern Africa, the Middle East", Best: "Libya, South America",
		},
		{Body: eclipses.Sun, Kind: eclipses.Partial, Date: planets.Date{Year: 2027, Month: 1, Day: 31}, Second: 24*3600 - 42, Gamma: 1.2, Size: 0.5, Seen: "southeastern Asia, western Indian Ocean"},
		{Body: eclipses.Moon, Kind: eclipses.Total, Date: planets.Date{Year: 2027, Month: 3, Day: 3}, Second: 5 * 3600, Gamma: -0.2, Size: 1.5, Outer: 2.5, Outside: 18030, Inside: 12000, Whole: 3600, Seen: "Americas"},
		{Body: eclipses.Moon, Kind: eclipses.Penumbral, Date: planets.Date{Year: 2027, Month: 4, Day: 3}, Second: 5 * 3600, Gamma: 1.4, Size: -0.2, Outer: 0.8, Outside: 10800},
	}
	if len(all) != len(want) {
		t.Fatalf("%d eclipses", len(all))
	}
	for i, e := range all {
		if e != want[i] {
			t.Errorf("read as %+v\n      not %+v", e, want[i])
		}
	}
	if of := EclipseTables(); len(of) != int(eclipses.Bodies) || of[eclipses.Moon].Letter != "L" || of[eclipses.Moon].Body != eclipses.Moon {
		t.Errorf("the tables are %+v", of)
	}
}

func TestEclipsesThatCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, change := range map[string][2]string{
		"no such day": {"10:07:50", "25:07:50"}, "a word for a figure": {"0.1421", "near"}, "a kind there is not": {"136   T", "136   Z"},
		"a row cut short": {"1.0790  25.5N  33.2E  82 258  06m23s", "1.0790"}, "an eclipse with no parts": {"2027 Jan 10", "2028 Jan 10"},
	} {
		if _, err := ReadEclipses(tables(eclipses.Sun, strings.Replace(sunFigures, change[0], change[1], 1), sunRegions)); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, page := range map[string]string{
		"parts with no eclipse":  sunRegions + "<tr><td>2029 Jan 10</td><td>Asia</td></tr>",
		"a short form not known": strings.Replace(sunRegions, "se Asia", "xq Asia", 1), "one in the path": strings.Replace(sunRegions, "Libia", "Lib.>", 1),
	} {
		if _, err := ReadEclipses(tables(eclipses.Sun, sunFigures, page)); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-181: an eclipse is told of when there is an article of its own: not one that
// leads elsewhere, nor one that two share.
func TestEclipsesWithAnArticle(t *testing.T) {
	t.Parallel()
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("titles") != "own|leads|none|shared" {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		_, _ = w.Write([]byte(`{"query":{"pages":[{"title":"own"},{"title":"leads","redirect":true},{"title":"none","missing":true},{"title":"shared"}]}}`))
	}))
	t.Cleanup(web.Close)
	names := []string{"own", "leads", "none", "shared", "shared"}
	all := make([]eclipses.Eclipse, len(names))
	for i := range all {
		all[i].Second = i
	}
	count, err := TellEclipses(context.Background(), web.Client(), web.URL, all, func(e eclipses.Eclipse) string { return names[e.Second] })
	if err != nil || count != 1 || !all[0].Told || all[4].Told {
		t.Errorf("%d are told of, %v: %v", count, all, err)
	}
	if _, err := TellEclipses(context.Background(), web.Client(), web.URL, all[:1], func(eclipses.Eclipse) string { return "other" }); err == nil {
		t.Error("a refusal is taken")
	}
}
