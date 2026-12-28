package importer

import (
	"fmt"
	"slices"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// A "S03" pack grabbed for S03E14-E19 that holds only S03E01-E13 (Rubble &
// Crew, BiMBAMBiNO) says so and asks to turn it down, not to match by hand.
func TestPackOfOtherEpisodesAsksToTurnItDown(t *testing.T) {
	ns := mediafiles.NamingDefaults()
	var eps []Episode
	for n := 1; n <= 19; n++ {
		eps = append(eps, Episode{Ref: mediafiles.EpisodeRef{ItemID: int64(n), Season: 3, Episode: n}, Name: fmt.Sprint("Ep ", n), SlotID: int64(100 + n), Wanted: n >= 14})
	}
	pack := "Rubble.and.Crew.S03.GERMAN.DL.1080p.WEB.H264-BiMBAMBiNO"
	tgt := ShowTarget{LibraryPath: "/lib", FolderName: "Rubble & Crew (2023)", Show: mediafiles.TitleRef{Name: "Rubble & Crew", Year: 2023},
		Order: mediafiles.OrderAired, Naming: &ns, Episodes: eps, ReleaseName: pack}
	var cands []Candidate
	for n := 1; n <= 13; n++ {
		name := fmt.Sprintf("rubble.and.crew.s03e%02d.german.dl.1080p.web.h264-bimbambino", n)
		cands = append(cands, Candidate{Path: "/dl/" + pack + "/" + name + "/" + name + ".mkv", Size: 573 << 20},
			Candidate{Path: "/dl/" + pack + "/" + name + "/" + name + ".nfo", Size: 1600})
	}
	plan := PlanEpisodes(cands, tgt)
	im := &Importer{SavePath: "/data"}
	files := []domain.SeenFile{{Name: "x.mkv"}}
	if got := im.nothingMatched(domain.Downloader{}, files, false, plan); got != OtherEpisodesWhy {
		t.Fatalf("reason %q, plan %+v", got, plan[0])
	}
	if CanImportAgain(OtherEpisodesWhy) {
		t.Fatal("importing the same pack again cannot help")
	}

	// One that waits for a person may be the only copy: the pack is not turned down.
	waits := slices.Clone(plan)
	for i := range waits {
		waits[i].Unmatched = waits[i].Method == "skip"
	}
	if got := im.nothingMatched(domain.Downloader{}, files, false, waits); got == OtherEpisodesWhy {
		t.Fatal("a pack with a video that waits for a person was turned down")
	}

	// A file whose name gives no episode keeps the match-by-hand line: it may hold a wanted one.
	plan = append(plan, mediafiles.PlanStep{SourceFile: "/dl/x/abc123.mkv", Method: "skip", Why: []string{"the file name gives no episode numbers; left alone"}})
	if got := im.nothingMatched(domain.Downloader{}, files, false, plan); got != noEpisodeWhy {
		t.Fatalf("with a hidden name: %q", got)
	}
}
