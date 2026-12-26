package mediafiles

import "github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"

// traitMatches says whether a named Trait matches, without the runtime (see
// traitMatchesAt). Fork: dubbed_only there does not match German.DL.Dubbed,
// which keeps the original audio beside the dub.
func traitMatches(trait string, p releasename.Result) (bool, string) {
	return traitMatchesAt(trait, p, 0)
}
