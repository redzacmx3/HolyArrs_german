package sources

import (
	"context"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// alsoReleaseSeason runs after askSaved (err is its answer). Fork: for a show
// that reads release names by TVmaze, German double episodes (S02E40-E41)
// often do not answer an episode search, so with nothing found the
// release-name season is asked too.
func alsoReleaseSeason(err error, ti mediafiles.Title, ep *epSlot, q Query, isShow bool, found *[]found, also func(Query) error) error {
	if err != nil || !isShow || ep == nil || len(*found) > 0 || ti.ReleaseNames() != mediafiles.ReleaseNumbersTVmaze {
		return err
	}
	season, _ := releaseNumbers(ti, ep.ref)
	sq := showQuery(ti, season, nil)
	sq.drops = q.drops
	return also(sq)
}

// nameRefs gives a show's episodes as its release names number them, for
// telling shows of the same name apart (show_namesake.go). Fork: a show can
// read release names by TMDB or TVmaze. A failed read keeps refs as they are.
func nameRefs(ctx context.Context, q database.Lister, titleID int64, refs []mediafiles.EpisodeRef) []mediafiles.EpisodeRef {
	ts, err := database.Select[mediafiles.Title](ctx, q, "titles", "id = ?", titleID)
	if err != nil || len(ts) == 0 {
		return refs
	}
	return mediafiles.ReleaseRefs(ts[0], refs)
}
