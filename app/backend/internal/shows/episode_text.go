package shows

import (
	"context"
	"net/http"
	"regexp"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// Library episode lists and History name episodes in the page's language
// (metadata.TextLanguage) where TMDB has a name for them, like the Explore
// title page. The Library record stays English for matching and file
// names; only the answer changes.

// maxTextSeasons caps the seasons one answer reads names for, so a long
// show's full list stays quick on a cold cache.
const maxTextSeasons = 40

// placeholderName is a stand-in name TMDB gives an episode with no
// translation yet ("Folge 5", "Episode 5").
var placeholderName = regexp.MustCompile(`^\p{L}+\.?\s*\d+$`)

// episodeNames reads, by TMDB season and episode number, the episode names
// of tmdbID's seasons in lang. English, a provider without season texts or
// a failed ask read nothing.
func episodeNames(ctx context.Context, p metadata.Provider, tmdbID, lang string, seasons []int) map[[2]int]string {
	if p == nil || tmdbID == "" || lang == "" || lang == "en" || len(seasons) == 0 {
		return nil
	}
	st, ok := metadata.SeasonTexterFor(ctx, p)
	if !ok {
		return nil
	}
	out := map[[2]int]string{}
	seen := map[int]bool{}
	for _, s := range seasons {
		if seen[s] || len(seen) >= maxTextSeasons {
			continue
		}
		seen[s] = true
		texts, err := st.SeasonText(ctx, tmdbID, s, lang)
		if err != nil {
			continue
		}
		for e, x := range texts {
			if x.Name != "" {
				out[[2]int{s, e}] = x.Name
			}
		}
	}
	return out
}

// localName is the page-language name for an episode named english, or
// english where there is none or it is only a numbered stand-in.
func localName(names map[[2]int]string, season, episode int, english string) string {
	n := names[[2]int{season, episode}]
	if n == "" || (placeholderName.MatchString(n) && english != "" && !placeholderName.MatchString(english)) {
		return english
	}
	return n
}

// titleTextLanguage is the page's language for a title's texts: "" when it
// is English or there is no provider, so callers skip the work.
func titleTextLanguage(r *http.Request, p metadata.Provider) string {
	if p == nil {
		return ""
	}
	if lang := metadata.TextLanguage(r); lang != "en" {
		return lang
	}
	return ""
}
