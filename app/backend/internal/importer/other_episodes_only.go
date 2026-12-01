package importer

import (
	"path/filepath"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// OtherEpisodesWhy is the reason of a pack whose every video names episodes
// of the show that the download was not grabbed for: a "S03" pack that holds
// only S03E01-E13, grabbed for S03E14-E19. Matching by hand would not help;
// the pack is turned down and searched again.
const OtherEpisodesWhy = "the download holds only other episodes, none it was grabbed for; turn it down and search again"

// notFilledWhy ends the plan line of a file whose episodes are not wanted
// (PlanEpisodes).
const notFilledWhy = " is not filled by this download; left alone"

// onlyOtherEpisodes reports a plan where at least one video matched episodes
// of the show and every video that is not a sample or an extra did so for
// episodes that are not wanted.
func onlyOtherEpisodes(plan []mediafiles.PlanStep) bool {
	other := 0
	for _, s := range plan {
		if !videoExt[strings.ToLower(filepath.Ext(s.SourceFile))] {
			continue
		}
		switch {
		case s.Method == "skip" && len(s.Why) > 0 && strings.HasSuffix(s.Why[0], notFilledWhy):
			other++
		case s.Method == "refuse" && len(s.Why) > 0 && s.Why[0] == "a sample, not the full video":
		default:
			return false
		}
	}
	return other > 0
}
