package releasename

import "slices"

// readGermanTags runs after the upstream language reading and adds what the
// fork needs: the subtitle languages the name gives ("German.Subbed",
// "GERMAN.SUBS", OmU; upstream reads them but keeps them to itself) for the
// release tags, and German DL/ML (read upstream as the "original" flag) set
// OriginalAudio, German ML also multi.
func readGermanTags(r *Result, subLangs []string, flags map[string]bool, has func(...string) bool) {
	for _, code := range subLangs {
		if !slices.Contains(r.SubLanguages, code) {
			r.SubLanguages = append(r.SubLanguages, code)
		}
	}
	if has("omu", "omdu", "omeu") {
		flags["omu"] = true
	}
	if len(r.Languages) > 0 && r.Languages[0] == "de" && flags["original"] {
		r.OriginalAudio = true
		if has("ml") {
			flags["multi"] = true
		}
	}
}
