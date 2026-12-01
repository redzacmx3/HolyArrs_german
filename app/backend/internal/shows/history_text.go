package shows

import (
	"net/http"

	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// Localize puts the page's titles and episodes in the asking page's
// language: title names from the texts kept with each title's details
// (no outside ask), episode names of TMDB shows from TMDB's season texts.
// Without a provider, in English or without text, the English record stays.
func (p *EventPage) Localize(r *http.Request, provider metadata.Provider) {
	lang := titleTextLanguage(r, provider)
	if p == nil || lang == "" {
		return
	}
	ctx := r.Context()
	if x, ok := metadata.TexterFor(ctx, provider); ok {
		for id, t := range p.titles {
			if t.tmdb == "" || (t.kind != "movie" && t.kind != "show") {
				continue
			}
			if text, kept := x.KeptText(ctx, t.kind, t.tmdb, lang); kept && text.Name != "" {
				t.name = text.Name
				p.titles[id] = t
			}
		}
	}
	// The seasons each TMDB show's named episodes are in.
	seasons := map[int64][]int{}
	tmdbShow := func(title int64) bool {
		t := p.titles[title]
		return t.kind == "show" && t.source == "tmdb" && t.tmdb != ""
	}
	for _, s := range p.slots {
		if !s.isTrack && tmdbShow(s.title) {
			seasons[s.title] = append(seasons[s.title], s.line.Season)
		}
	}
	for id, l := range p.items {
		if title := p.itemTitle[id]; tmdbShow(title) {
			seasons[title] = append(seasons[title], l.Season)
		}
	}
	names := map[int64]map[[2]int]string{}
	for title, ss := range seasons {
		names[title] = episodeNames(ctx, provider, p.titles[title].tmdb, lang, ss)
	}
	for id, s := range p.slots {
		if n := names[s.title]; n != nil && !s.isTrack {
			s.line.Name = localName(n, s.line.Season, s.line.Episode, s.line.Name)
			p.slots[id] = s
		}
	}
	for id, l := range p.items {
		if n := names[p.itemTitle[id]]; n != nil {
			l.Name = localName(n, l.Season, l.Episode, l.Name)
			p.items[id] = l
		}
	}
}
