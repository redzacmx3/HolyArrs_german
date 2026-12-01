package shows

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
)

// germanTexts is a provider with German season and title texts; anything
// else it is asked panics (the embedded Provider is nil).
type germanTexts struct {
	metadata.Provider
	asked []int
}

func (g *germanTexts) SeasonText(_ context.Context, tmdbID string, season int, lang string) (map[int]metadata.TitleText, error) {
	g.asked = append(g.asked, season)
	if tmdbID != "100" || lang != "de" {
		return nil, nil
	}
	return map[int]map[int]metadata.TitleText{
		1: {1: {Name: "Der Anfang"}, 2: {Name: "Folge 2"}},
	}[season], nil
}

func (g *germanTexts) KeptText(_ context.Context, kind, tmdbID, lang string) (metadata.TitleText, bool) {
	if kind == "show" && tmdbID == "100" && lang == "de" {
		return metadata.TitleText{Name: "Die Laborserie"}, true
	}
	return metadata.TitleText{}, true
}

func TestLocalName(t *testing.T) {
	names := map[[2]int]string{{1, 1}: "Der Anfang", {1, 2}: "Folge 2", {1, 3}: "Episode 3"}
	for _, c := range []struct {
		s, e          int
		english, want string
	}{
		{1, 1, "Pilot", "Der Anfang"},
		{1, 2, "Second", "Second"},       // a stand-in keeps the real English name
		{1, 3, "Episode 3", "Episode 3"}, // both stand-ins: the German one is fine
		{1, 4, "Gone", "Gone"},
	} {
		if got := localName(names, c.s, c.e, c.english); got != c.want {
			t.Errorf("S%dE%d: %q, want %q", c.s, c.e, got, c.want)
		}
	}
}

// The Library episode list names episodes in the page's language, and
// stays English for an English page or without season texts.
func TestEpisodeListInPageLanguage(t *testing.T) {
	svc, s, _, _ := addShowService(t)
	ctx := context.Background()
	addShowFolder(t, s)
	id, _, err := svc.AddShow(ctx, "tmdb:100", ShowAddOptions{Seasons: "none", NewSeasons: "none"}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	g := &germanTexts{}
	m := http.NewServeMux()
	(&EpisodeHandlers{Store: s, Lib: svc.Service, Metadata: g, Fail: func(w http.ResponseWriter, err error) { ShowError(w, err, nil) },
		Trim: func(context.Context, map[int64][]EpisodeSlot) {},
		TitleID: func(w http.ResponseWriter, r *http.Request) (mediafiles.Title, bool) {
			var x mediafiles.Title
			err := database.Get(r.Context(), s.Read(), "titles", id, &x)
			return x, err == nil
		}}).Routes(m)
	names := func(lang string) map[string]string {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/v1/titles/"+strconv.FormatInt(id, 10)+"/episodes?season=1", nil)
		req.Header.Set("X-HolyArrs-Language", lang)
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, req)
		var body struct {
			Episodes []EpisodeView `json:"episodes"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		out := map[string]string{}
		for _, e := range body.Episodes {
			out[strconv.Itoa(e.Episode)] = e.Name
		}
		return out
	}
	if got := names("de"); got["1"] != "Der Anfang" || got["2"] != "Second" {
		t.Fatalf("German list %v", got)
	}
	if len(g.asked) != 1 || g.asked[0] != 1 {
		t.Fatalf("asked seasons %v", g.asked)
	}
	g.asked = nil
	if got := names("en"); got["1"] != "Pilot" || len(g.asked) != 0 {
		t.Fatalf("English list %v, asked %v", got, g.asked)
	}
	// The record itself stays English.
	if n := episodes(t, s, id)["S01E01"]; n.Name != "Pilot" {
		t.Fatalf("record renamed: %+v", n)
	}
}

// History names the show and its episodes in the page's language.
func TestHistoryInPageLanguage(t *testing.T) {
	svc, s, _, _ := addShowService(t)
	ctx := context.Background()
	addShowFolder(t, s)
	id, _, err := svc.AddShow(ctx, "tmdb:100", ShowAddOptions{Seasons: "none", NewSeasons: "none"}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	var slot int64
	if err := s.Read().QueryRow(`SELECT s.id FROM slots s JOIN items i ON i.id = s.item_id WHERE i.title_id = ? AND json_extract(i.numbers, '$.season') = 1 AND json_extract(i.numbers, '$.episode') = 1`, id).Scan(&slot); err != nil {
		t.Fatal(err)
	}
	if err := s.AddEvent(ctx, &database.Event{Kind: "grabbed", TitleID: &id, SlotID: &slot, Actor: database.Actor{Kind: "system"}}); err != nil {
		t.Fatal(err)
	}
	read := func(p metadata.Provider, lang string) EventView {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
		req.Header.Set("X-HolyArrs-Language", lang)
		w := httptest.NewRecorder()
		listEvents(s, p, w, req)
		var body struct {
			Events []EventView `json:"events"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Events) == 0 || body.Events[0].Kind != "grabbed" {
			t.Fatalf("%v %s", err, w.Body.String())
		}
		return body.Events[0]
	}
	if v := read(&germanTexts{}, "de"); v.TitleName != "Die Laborserie" || v.Episode != "S01E01 Der Anfang" {
		t.Fatalf("German row %q %q", v.TitleName, v.Episode)
	}
	if v := read(&germanTexts{}, "en"); v.TitleName != "Lab Show" || v.Episode != "S01E01 Pilot" {
		t.Fatalf("English row %q %q", v.TitleName, v.Episode)
	}
	if v := read(nil, "de"); v.TitleName != "Lab Show" {
		t.Fatalf("no provider %q", v.TitleName)
	}
}
