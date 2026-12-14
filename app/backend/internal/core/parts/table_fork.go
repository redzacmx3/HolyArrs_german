package parts

// Fork: the pick wish routes (per title, season or episode, and per kind)
// and the library upkeep routes, kept here so table.go stays upstream's.
func init() {
	for r, o := range map[string]Owner{
		"GET /api/v1/titles/{id}/wishes":              ByTitle,
		"PUT /api/v1/titles/{id}/wishes":              ByTitle,
		"POST /api/v1/titles/{id}/wishes/preview":     ByTitle,
		"GET /api/v1/settings/wishes/{kind}":          Media,
		"PUT /api/v1/settings/wishes/{kind}":          Media,
		"POST /api/v1/settings/wishes/{kind}/preview": Media,
		"GET /api/v1/upkeep":                          Media,
		"PUT /api/v1/settings/upkeep":                 Media,
		"POST /api/v1/upkeep/apply":                   Media,
	} {
		routeOwners[r] = o
	}
}
