package sources

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/webjson"

	"inkcosmos/internal/domain/eclipses"
)

const (
	service = "Wikipedia"
	// titlesAtOnce is how many titles one request may name.
	titlesAtOnce = 50
)

// Titled are those of titles that have an article of their own: one that only
// leads to another is left out.
func Titled(ctx context.Context, client *http.Client, api string, titles []string) (map[string]bool, error) {
	out := map[string]bool{}
	for some := range slices.Chunk(titles, titlesAtOnce) {
		var got struct {
			Query struct {
				Pages []struct {
					Title             string
					Missing, Redirect bool
				}
			}
		}
		query := url.Values{"action": {"query"}, "prop": {"info"}, "format": {"json"}, "formatversion": {"2"}, "titles": {strings.Join(some, "|")}}
		if err := webjson.Get(ctx, client, service, api+"?"+query.Encode(), nil, &got); err != nil {
			return nil, err
		}
		for _, p := range got.Query.Pages {
			if !p.Missing && !p.Redirect {
				out[p.Title] = true
			}
		}
	}
	return out, nil
}

// TellEclipses marks the eclipses that have an article of their own, which title
// names, with how many they are. Two in one month would share a name, so neither
// has.
func TellEclipses(ctx context.Context, client *http.Client, api string, all []eclipses.Eclipse, title func(eclipses.Eclipse) string) (count int, err error) {
	var titles []string
	of := map[string]int{}
	for _, e := range all {
		name := title(e)
		if of[name]++; of[name] == 1 {
			titles = append(titles, name)
		}
	}
	has, err := Titled(ctx, client, api, titles)
	if err != nil {
		return 0, err
	}
	for i := range all {
		name := title(all[i])
		if all[i].Told = has[name] && of[name] == 1; all[i].Told {
			count++
		}
	}
	return count, nil
}
