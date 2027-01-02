package database

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"testing/fstest"
)

// A fork renumbers its own migration after the upstream one that took its
// number: the fork's migration is not run again, its record moves to the
// new number, and the upstream migration that now sits below the newest
// applied number still runs.
func TestForkMigrationRenumberedBehindUpstream(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	base := upTo(t, 122)
	withFork := fstest.MapFS{}
	for n, f := range base.(fstest.MapFS) {
		withFork[n] = f
	}
	// Running this twice would fail: the table exists.
	withFork["0123_fork_feature.sql"] = &fstest.MapFile{Data: []byte(`CREATE TABLE fork_feature (id INTEGER PRIMARY KEY);`)}
	s, err := Open(dir, Options{MainMigrations: withFork})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	updated := fstest.MapFS{}
	for n, f := range base.(fstest.MapFS) {
		updated[n] = f
	}
	updated["0123_upstream_feature.sql"] = &fstest.MapFile{Data: []byte(`CREATE TABLE upstream_feature (id INTEGER PRIMARY KEY);`)}
	updated["0124_fork_feature.sql"] = withFork["0123_fork_feature.sql"]
	s, err = Open(dir, Options{MainMigrations: updated})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	defer s.Close()
	var n int
	if err := s.Read().QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name IN ('fork_feature', 'upstream_feature')`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("tables %d %v", n, err)
	}
	rows := map[int]string{}
	r, err := s.Read().QueryContext(ctx, `SELECT version, name FROM schema_migrations WHERE version >= 123`)
	if err != nil {
		t.Fatal(err)
	}
	for r.Next() {
		var v int
		var name string
		_ = r.Scan(&v, &name)
		rows[v] = name
	}
	_ = r.Close()
	if len(rows) != 2 || rows[123] != "0123_upstream_feature.sql" || rows[124] != "0124_fork_feature.sql" {
		t.Fatalf("records %v", rows)
	}
}

// A database with no gaps runs nothing new on a plain restart.
func TestNoMigrationRunsTwice(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		s, err := Open(dir, Options{})
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		_ = s.Close()
	}
}

// forkLayout opens a database made from upstream's migrations up to below
// and the fork's own migrations under the names they had then, then opens
// it again with today's migrations.
func forkLayout(t *testing.T, below int, then map[string]string) *Store {
	t.Helper()
	all := upTo(t, 1<<30).(fstest.MapFS)
	old := upTo(t, below).(fstest.MapFS)
	for oldName, now := range then {
		f, ok := all[now]
		if !ok {
			t.Fatalf("no %s", now)
		}
		old[oldName] = f
	}
	dir := t.TempDir()
	s, err := Open(dir, Options{MainMigrations: old})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = Open(dir, Options{MainMigrations: all})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// countRecords counts the schema_migrations records with these names.
func countRecords(t *testing.T, s *Store, names ...string) int {
	t.Helper()
	q := `SELECT count(*) FROM schema_migrations WHERE name IN ('` + strings.Join(names, `', '`) + `')`
	var n int
	if err := s.Read().QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The 1.3.6 sync moved the fork's migrations from 0160-0164 behind
// upstream's new 0160-0162, and the 1.3.15 and 1.3.21 syncs moved them
// again (now 0185-0189). A database made with the 1.3.0 fork layout runs upstream's
// new migrations and none of the fork's again, and a new database keeps
// the size_per_minute trait kind although own_trait_language now runs after
// own_trait_per_minute.
func TestFork136Renumbering(t *testing.T) {
	s := forkLayout(t, 159, map[string]string{
		"0160_own_trait_language.sql":   "0247_own_trait_language.sql",
		"0161_library_upkeep.sql":       "0248_library_upkeep.sql",
		"0162_pick_wishes.sql":          "0249_pick_wishes.sql",
		"0163_release_numbers.sql":      "0245_release_numbers.sql",
		"0164_own_trait_per_minute.sql": "0246_own_trait_per_minute.sql",
	})
	if n := countRecords(t, s, "0160_plugin_download_types.sql", "0161_sdr_4k_presets.sql", "0162_lidarr_side_keys.sql",
		"0163_subtitle_transcribed.sql", "0245_release_numbers.sql", "0246_own_trait_per_minute.sql",
		"0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql"); n != 9 {
		t.Fatalf("records %d", n)
	}

	fresh, err := Open(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	var ddl string
	if err := fresh.Read().QueryRow(`SELECT sql FROM sqlite_master WHERE name = 'own_traits'`).Scan(&ddl); err != nil || !strings.Contains(ddl, "'size_per_minute'") || !strings.Contains(ddl, "'language'") {
		t.Fatalf("own_traits on a new database: %v %s", err, ddl)
	}
}

// The 1.3.15 sync moved the fork's migrations from 0163-0167 behind
// upstream's new 0163-0170 (and later on to 0185-0189). A database made with the 1.3.6 fork layout runs
// upstream's eight and none of the fork's again.
func TestFork1315Renumbering(t *testing.T) {
	s := forkLayout(t, 162, map[string]string{
		"0163_release_numbers.sql":      "0245_release_numbers.sql",
		"0164_own_trait_per_minute.sql": "0246_own_trait_per_minute.sql",
		"0165_own_trait_language.sql":   "0247_own_trait_language.sql",
		"0166_library_upkeep.sql":       "0248_library_upkeep.sql",
		"0167_pick_wishes.sql":          "0249_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0163_subtitle_transcribed.sql", "0164_after_import_type_categories.sql", "0165_slot_keep_up_to_date.sql",
		"0166_user_opens_on.sql", "0167_ask_four_k.sql", "0168_media_server_owned.sql", "0169_invite_media_account.sql",
		"0170_close_removed_downloader_downloads.sql", "0245_release_numbers.sql", "0246_own_trait_per_minute.sql",
		"0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql"); n != 13 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 163 AND 170`).Scan(&v); err != nil || v != 8 {
		t.Fatalf("versions %d %v", v, err)
	}
}

// The 1.3.25 sync moved the fork's migrations from 0171-0175 behind
// upstream's new 0171-0181 (and 1.3.28 on to 0185-0189). A database made
// with the 1.3.15 fork layout runs upstream's new ones and none of the
// fork's again.
func TestFork1325Renumbering(t *testing.T) {
	s := forkLayout(t, 170, map[string]string{
		"0171_release_numbers.sql":      "0245_release_numbers.sql",
		"0172_own_trait_per_minute.sql": "0246_own_trait_per_minute.sql",
		"0173_own_trait_language.sql":   "0247_own_trait_language.sql",
		"0174_library_upkeep.sql":       "0248_library_upkeep.sql",
		"0175_pick_wishes.sql":          "0249_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0171_refresh_full_other_names.sql", "0172_replaced_torrent_category.sql", "0173_person_folders.sql",
		"0174_plex_watchlist_add.sql", "0175_version_ask_line.sql", "0176_cleanup_rules.sql", "0177_album_editions.sql",
		"0178_removal_retry.sql", "0179_show_pilot.sql", "0180_album_user_choices.sql", "0181_telegram_topic.sql", "0182_version_new_episodes.sql", "0183_silo_media_server.sql", "0184_silo_user_links.sql", "0245_release_numbers.sql",
		"0246_own_trait_per_minute.sql", "0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql"); n != 19 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 171 AND 189`).Scan(&v); err != nil || v != 19 {
		t.Fatalf("versions %d %v", v, err)
	}
}

// The 1.3.28 sync moved the fork's migrations from 0182-0186 behind
// upstream's new 0182-0184. A database made with the 1.3.25 fork layout runs
// upstream's three and none of the fork's again.
func TestFork1328Renumbering(t *testing.T) {
	s := forkLayout(t, 181, map[string]string{
		"0182_release_numbers.sql":      "0245_release_numbers.sql",
		"0183_own_trait_per_minute.sql": "0246_own_trait_per_minute.sql",
		"0184_own_trait_language.sql":   "0247_own_trait_language.sql",
		"0185_library_upkeep.sql":       "0248_library_upkeep.sql",
		"0186_pick_wishes.sql":          "0249_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0182_version_new_episodes.sql", "0183_silo_media_server.sql", "0184_silo_user_links.sql",
		"0245_release_numbers.sql", "0246_own_trait_per_minute.sql", "0247_own_trait_language.sql",
		"0248_library_upkeep.sql", "0249_pick_wishes.sql"); n != 8 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 182 AND 189`).Scan(&v); err != nil || v != 8 {
		t.Fatalf("versions %d %v", v, err)
	}
}

// The 1.4.0 sync (extended to 1.4.5) moved the fork's migrations from 0185-0189 behind
// upstream's new 0185-0232 (1.4.5) and added own_trait_renamed_kept (now 0239). A database
// made with the 1.3.28 fork layout runs upstream's new ones and none of the
// fork's again, and own_traits ends with upstream's renamed column and the
// fork's trait kinds, on that database and on a new one.
func TestFork140Renumbering(t *testing.T) {
	s := forkLayout(t, 184, map[string]string{
		"0185_release_numbers.sql":      "0245_release_numbers.sql",
		"0186_own_trait_per_minute.sql": "0246_own_trait_per_minute.sql",
		"0187_own_trait_language.sql":   "0247_own_trait_language.sql",
		"0188_library_upkeep.sql":       "0248_library_upkeep.sql",
		"0189_pick_wishes.sql":          "0249_pick_wishes.sql",
	})
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 185 AND 238`).Scan(&v); err != nil || v != 52 {
		t.Fatalf("versions %d %v", v, err)
	}
	if n := countRecords(t, s, "0185_storage_groups.sql", "0216_own_trait_renamed.sql", "0224_saved_trailers.sql",
		"0245_release_numbers.sql", "0246_own_trait_per_minute.sql", "0247_own_trait_language.sql",
		"0248_library_upkeep.sql", "0249_pick_wishes.sql", "0250_own_trait_renamed_kept.sql"); n != 9 {
		t.Fatalf("records %d", n)
	}
	fresh, err := Open(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	for name, db := range map[string]*Store{"updated": s, "new": fresh} {
		var ddl string
		if err := db.Read().QueryRow(`SELECT sql FROM sqlite_master WHERE name = 'own_traits'`).Scan(&ddl); err != nil ||
			!strings.Contains(ddl, "'size_per_minute'") || !strings.Contains(ddl, "'language'") || !strings.Contains(ddl, "'specs'") || !strings.Contains(ddl, "renamed") {
			t.Fatalf("own_traits on the %s database: %v %s", name, err, ddl)
		}
	}
}

// The 1.4.8 sync moved the fork's migrations from 0233-0238 one number behind
// upstream's new 0233_poster_url_metadata_v1. A database made with the 1.4.5
// fork layout runs upstream's new one and none of the fork's again.
func TestFork148Renumbering(t *testing.T) {
	s := forkLayout(t, 232, map[string]string{
		"0233_release_numbers.sql":        "0245_release_numbers.sql",
		"0234_own_trait_per_minute.sql":   "0246_own_trait_per_minute.sql",
		"0235_own_trait_language.sql":     "0247_own_trait_language.sql",
		"0236_library_upkeep.sql":         "0248_library_upkeep.sql",
		"0237_pick_wishes.sql":            "0249_pick_wishes.sql",
		"0238_own_trait_renamed_kept.sql": "0250_own_trait_renamed_kept.sql",
	})
	if n := countRecords(t, s, "0233_poster_url_metadata_v1.sql", "0245_release_numbers.sql", "0246_own_trait_per_minute.sql",
		"0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql", "0250_own_trait_renamed_kept.sql"); n != 7 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 233 AND 239`).Scan(&v); err != nil || v != 7 {
		t.Fatalf("versions %d %v", v, err)
	}
}

// The 1.4.14 sync moved the fork's migrations from 0234-0239 behind
// upstream's new 0234-0242. Upstream's 0234_own_trait_specs rebuilds
// own_traits; the fork's copy of it keeps the fork's trait kinds. A database
// made with the 1.4.8 fork layout, holding a language and a per-minute trait
// and a renamed one, runs upstream's nine and none of the fork's again, and
// keeps every trait as it was.
func TestFork1414Renumbering(t *testing.T) {
	all := upTo(t, 1<<30).(fstest.MapFS)
	old := upTo(t, 233).(fstest.MapFS)
	for oldName, now := range map[string]string{
		"0234_release_numbers.sql":        "0245_release_numbers.sql",
		"0235_own_trait_per_minute.sql":   "0246_own_trait_per_minute.sql",
		"0236_own_trait_language.sql":     "0247_own_trait_language.sql",
		"0237_library_upkeep.sql":         "0248_library_upkeep.sql",
		"0238_pick_wishes.sql":            "0249_pick_wishes.sql",
		"0239_own_trait_renamed_kept.sql": "0250_own_trait_renamed_kept.sql",
	} {
		old[oldName] = all[now]
	}
	// The 1.4.8 fork's own_traits, as 0239_own_trait_renamed_kept left it.
	old["0239_own_trait_renamed_kept.sql"] = &fstest.MapFile{Data: []byte(fork148OwnTraits)}
	dir := t.TempDir()
	ctx := context.Background()
	s, err := Open(dir, Options{MainMigrations: old})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO own_traits (id, created_at, updated_at, name, match, terms, specs, renamed) VALUES
			(3, 'c', 'u', 'German', 'language', '["de"]', '[]', 0),
			(5, 'c', 'u', 'Micro', 'size_per_minute', '["-10"]', '[]', 0),
			(7, 'c', 'u', 'Old name', 'name', '["x"]', '[]', 1)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = Open(dir, Options{MainMigrations: all})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	defer s.Close()
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 234 AND 250`).Scan(&v); err != nil || v != 17 {
		t.Fatalf("versions %d %v", v, err)
	}
	if n := countRecords(t, s, "0234_own_trait_specs.sql", "0242_downloads_indexes.sql", "0245_release_numbers.sql",
		"0246_own_trait_per_minute.sql", "0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql",
		"0250_own_trait_renamed_kept.sql"); n != 8 {
		t.Fatalf("records %d", n)
	}
	var kept string
	if err := s.Read().QueryRow(`SELECT group_concat(id||match||renamed, ',') FROM (SELECT * FROM own_traits ORDER BY id)`).Scan(&kept); err != nil ||
		kept != "3language0,5size_per_minute0,7name1" {
		t.Fatalf("traits %q %v", kept, err)
	}
	if err := s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO own_traits (created_at, updated_at, name, match, specs) VALUES ('c', 'u', 'Latino', 'specs', '[{"kind":"language","value":"es-419"}]')`)
		return err
	}); err != nil {
		t.Fatalf("specs trait: %v", err)
	}
}

// The 1.4.16 sync moved the fork's migrations from 0243-0248 behind upstream's
// new 0243 and 0244. A database made with the 1.4.15 fork layout runs
// upstream's two and none of the fork's again.
func TestFork1416Renumbering(t *testing.T) {
	s := forkLayout(t, 242, map[string]string{
		"0243_release_numbers.sql":        "0245_release_numbers.sql",
		"0244_own_trait_per_minute.sql":   "0246_own_trait_per_minute.sql",
		"0245_own_trait_language.sql":     "0247_own_trait_language.sql",
		"0246_library_upkeep.sql":         "0248_library_upkeep.sql",
		"0247_pick_wishes.sql":            "0249_pick_wishes.sql",
		"0248_own_trait_renamed_kept.sql": "0250_own_trait_renamed_kept.sql",
	})
	if n := countRecords(t, s, "0243_library_folder_marker.sql", "0244_subtitle_site_ids.sql", "0245_release_numbers.sql",
		"0246_own_trait_per_minute.sql", "0247_own_trait_language.sql", "0248_library_upkeep.sql", "0249_pick_wishes.sql",
		"0250_own_trait_renamed_kept.sql"); n != 8 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 243 AND 250`).Scan(&v); err != nil || v != 8 {
		t.Fatalf("versions %d %v", v, err)
	}
	if err := s.Read().QueryRow(`SELECT count(*) FROM pragma_table_info('library_folders') WHERE name = 'marker'`).Scan(&v); err != nil || v != 1 {
		t.Fatalf("library_folders.marker %d %v", v, err)
	}
}

// Upstream 1.4.26 left gaps in its numbers (0275 to 0338), so the fork's
// migrations keep 0245-0250. A database made with the 1.4.19 fork layout runs
// upstream's seven new ones and none of the fork's again, and keeps the
// fork's trait kinds.
func TestFork1426KeepsNumbers(t *testing.T) {
	s := forkLayout(t, 250, map[string]string{})
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 245 AND 250`).Scan(&v); err != nil || v != 6 {
		t.Fatalf("fork versions %d %v", v, err)
	}
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version > 250`).Scan(&v); err != nil || v != 7 {
		t.Fatalf("upstream versions %d %v", v, err)
	}
	if err := s.Write(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO own_traits (created_at, updated_at, name, match, terms) VALUES ('c', 'u', 'Deutsch', 'language', '["de"]')`)
		return err
	}); err != nil {
		t.Fatalf("language trait: %v", err)
	}
}

const fork148OwnTraits = `-- Fork: on a new database 0216_own_trait_renamed runs before the fork's own
-- trait rebuilds (0235, 0236), which drop its renamed column; on a database
-- from an older fork it ran after them. This rebuild has the column either
-- way. It runs in the same update as 0216, while every trait still has
-- renamed = 0, so leaving the column at its default loses nothing. The
-- check also takes upstream's hand-built traits (match "specs", 1.4.0),
-- which upstream's own check still turns away.
CREATE TABLE own_traits_new (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT NOT NULL,
  created_by TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(created_by)),
  updated_at TEXT NOT NULL,
  updated_by TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(updated_by)),
  name TEXT NOT NULL,
  match TEXT NOT NULL CHECK(match IN ('name', 'group', 'size', 'language', 'size_per_minute', 'specs')),
  terms TEXT NOT NULL DEFAULT '[]' CHECK(json_valid(terms)),
  source TEXT NOT NULL DEFAULT '',
  source_id TEXT NOT NULL DEFAULT '',
  specs TEXT NOT NULL DEFAULT '[]' CHECK(json_valid(specs)),
  renamed INTEGER NOT NULL DEFAULT 0
);
INSERT INTO own_traits_new (id, created_at, created_by, updated_at, updated_by, name, match, terms, source, source_id, specs)
  SELECT id, created_at, created_by, updated_at, updated_by, name, match, terms, source, source_id, specs FROM own_traits;
INSERT INTO sqlite_sequence (name, seq)
  SELECT 'own_traits_new', seq FROM sqlite_sequence WHERE name = 'own_traits'
  AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'own_traits_new');
UPDATE sqlite_sequence SET seq = max(seq, (SELECT seq FROM sqlite_sequence WHERE name = 'own_traits'))
  WHERE name = 'own_traits_new' AND EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'own_traits');
DROP TABLE own_traits;
ALTER TABLE own_traits_new RENAME TO own_traits;
CREATE UNIQUE INDEX own_traits_name ON own_traits(lower(name));
CREATE UNIQUE INDEX own_traits_source ON own_traits(source, source_id) WHERE source != '';
`
