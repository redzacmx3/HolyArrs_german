package downloads

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// A card tells a copy that already reaches good enough from one below it
// (no wanted audio language), so Review only offers keeping the first.
func TestDecisionSaysWhetherTheCopyIsGoodEnough(t *testing.T) {
	t.Parallel()
	x := seed41(t, mediafiles.SlotNeedsADecision, "finished")
	save := t.TempDir()
	dir := filepath.Join(save, "Ein.Anderer.Name.2020.German.DL.1080p.BluRay.x264-GROUP")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grp-ean.mkv"), make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	exec41(t, x.s, `UPDATE downloads SET save_path = ?, files_seen = ? WHERE id = ?`, save,
		`[{"name":"Ein.Anderer.Name.2020.German.DL.1080p.BluRay.x264-GROUP/grp-ean.mkv","size":4096}]`, x.dlID)
	exec41(t, x.s, "UPDATE slots SET last_reason = 'no file in the download matched this movie; match the files by hand' WHERE id = ?", x.slotID)
	do(t, "POST", x.srv.URL+"/api/v1/needs-decision/"+itoa(x.slotID)+"/decide", `{"action":"import"}`, 200)

	card := func(good int) DecisionView {
		t.Helper()
		exec41(t, x.s, "UPDATE slots SET state = 'needs_a_decision', good_enough = ? WHERE id = ?", good, x.slotID)
		var out struct {
			Items []DecisionView `json:"items"`
		}
		_ = json.Unmarshal(do(t, "GET", x.srv.URL+"/api/v1/needs-decision", "", 200), &out)
		if len(out.Items) != 1 {
			t.Fatalf("items %+v", out.Items)
		}
		return out.Items[0]
	}
	if c := card(0); !c.HasCopy || c.CopyGoodEnough {
		t.Fatalf("below good enough: has_copy %v copy_good_enough %v", c.HasCopy, c.CopyGoodEnough)
	}
	if c := card(1); !c.HasCopy || !c.CopyGoodEnough {
		t.Fatalf("good enough: has_copy %v copy_good_enough %v", c.HasCopy, c.CopyGoodEnough)
	}
}
