package database

import (
	"context"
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
		"0160_own_trait_language.sql":   "0236_own_trait_language.sql",
		"0161_library_upkeep.sql":       "0237_library_upkeep.sql",
		"0162_pick_wishes.sql":          "0238_pick_wishes.sql",
		"0163_release_numbers.sql":      "0234_release_numbers.sql",
		"0164_own_trait_per_minute.sql": "0235_own_trait_per_minute.sql",
	})
	if n := countRecords(t, s, "0160_plugin_download_types.sql", "0161_sdr_4k_presets.sql", "0162_lidarr_side_keys.sql",
		"0163_subtitle_transcribed.sql", "0234_release_numbers.sql", "0235_own_trait_per_minute.sql",
		"0236_own_trait_language.sql", "0237_library_upkeep.sql", "0238_pick_wishes.sql"); n != 9 {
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
		"0163_release_numbers.sql":      "0234_release_numbers.sql",
		"0164_own_trait_per_minute.sql": "0235_own_trait_per_minute.sql",
		"0165_own_trait_language.sql":   "0236_own_trait_language.sql",
		"0166_library_upkeep.sql":       "0237_library_upkeep.sql",
		"0167_pick_wishes.sql":          "0238_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0163_subtitle_transcribed.sql", "0164_after_import_type_categories.sql", "0165_slot_keep_up_to_date.sql",
		"0166_user_opens_on.sql", "0167_ask_four_k.sql", "0168_media_server_owned.sql", "0169_invite_media_account.sql",
		"0170_close_removed_downloader_downloads.sql", "0234_release_numbers.sql", "0235_own_trait_per_minute.sql",
		"0236_own_trait_language.sql", "0237_library_upkeep.sql", "0238_pick_wishes.sql"); n != 13 {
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
		"0171_release_numbers.sql":      "0234_release_numbers.sql",
		"0172_own_trait_per_minute.sql": "0235_own_trait_per_minute.sql",
		"0173_own_trait_language.sql":   "0236_own_trait_language.sql",
		"0174_library_upkeep.sql":       "0237_library_upkeep.sql",
		"0175_pick_wishes.sql":          "0238_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0171_refresh_full_other_names.sql", "0172_replaced_torrent_category.sql", "0173_person_folders.sql",
		"0174_plex_watchlist_add.sql", "0175_version_ask_line.sql", "0176_cleanup_rules.sql", "0177_album_editions.sql",
		"0178_removal_retry.sql", "0179_show_pilot.sql", "0180_album_user_choices.sql", "0181_telegram_topic.sql", "0182_version_new_episodes.sql", "0183_silo_media_server.sql", "0184_silo_user_links.sql", "0234_release_numbers.sql",
		"0235_own_trait_per_minute.sql", "0236_own_trait_language.sql", "0237_library_upkeep.sql", "0238_pick_wishes.sql"); n != 19 {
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
		"0182_release_numbers.sql":      "0234_release_numbers.sql",
		"0183_own_trait_per_minute.sql": "0235_own_trait_per_minute.sql",
		"0184_own_trait_language.sql":   "0236_own_trait_language.sql",
		"0185_library_upkeep.sql":       "0237_library_upkeep.sql",
		"0186_pick_wishes.sql":          "0238_pick_wishes.sql",
	})
	if n := countRecords(t, s, "0182_version_new_episodes.sql", "0183_silo_media_server.sql", "0184_silo_user_links.sql",
		"0234_release_numbers.sql", "0235_own_trait_per_minute.sql", "0236_own_trait_language.sql",
		"0237_library_upkeep.sql", "0238_pick_wishes.sql"); n != 8 {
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
		"0185_release_numbers.sql":      "0234_release_numbers.sql",
		"0186_own_trait_per_minute.sql": "0235_own_trait_per_minute.sql",
		"0187_own_trait_language.sql":   "0236_own_trait_language.sql",
		"0188_library_upkeep.sql":       "0237_library_upkeep.sql",
		"0189_pick_wishes.sql":          "0238_pick_wishes.sql",
	})
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 185 AND 238`).Scan(&v); err != nil || v != 52 {
		t.Fatalf("versions %d %v", v, err)
	}
	if n := countRecords(t, s, "0185_storage_groups.sql", "0216_own_trait_renamed.sql", "0224_saved_trailers.sql",
		"0234_release_numbers.sql", "0235_own_trait_per_minute.sql", "0236_own_trait_language.sql",
		"0237_library_upkeep.sql", "0238_pick_wishes.sql", "0239_own_trait_renamed_kept.sql"); n != 9 {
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
		"0233_release_numbers.sql":        "0234_release_numbers.sql",
		"0234_own_trait_per_minute.sql":   "0235_own_trait_per_minute.sql",
		"0235_own_trait_language.sql":     "0236_own_trait_language.sql",
		"0236_library_upkeep.sql":         "0237_library_upkeep.sql",
		"0237_pick_wishes.sql":            "0238_pick_wishes.sql",
		"0238_own_trait_renamed_kept.sql": "0239_own_trait_renamed_kept.sql",
	})
	if n := countRecords(t, s, "0233_poster_url_metadata_v1.sql", "0234_release_numbers.sql", "0235_own_trait_per_minute.sql",
		"0236_own_trait_language.sql", "0237_library_upkeep.sql", "0238_pick_wishes.sql", "0239_own_trait_renamed_kept.sql"); n != 7 {
		t.Fatalf("records %d", n)
	}
	var v int
	if err := s.Read().QueryRow(`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 233 AND 239`).Scan(&v); err != nil || v != 7 {
		t.Fatalf("versions %d %v", v, err)
	}
}
