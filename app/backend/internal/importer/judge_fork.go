package importer

import (
	"context"
	"database/sql"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// goodByItem says whether an imported file is good enough for an episode by
// that episode's own rules (mediafiles.RulesFor): a wish can ask for more or
// less than the Version does.
func goodByItem(ctx context.Context, tx *sql.Tx, pr mediafiles.PickRules, name, group string, f *mediafiles.File, v mediafiles.Version, t mediafiles.Title) func(itemID int64) bool {
	return func(itemID int64) bool {
		ge, _ := mediafiles.ImportedFile(mediafiles.JudgeName(name, f.MediaInfo), group, f.MediaInfo, v, t, mediafiles.RulesFor(ctx, tx, pr, itemID).Body)
		return ge
	}
}
