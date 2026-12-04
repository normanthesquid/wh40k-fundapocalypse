package main

// checkFactionKeywords is rule 13: every unit a faction fields has a Faction keyword, from its own datasheet or,
// for a library datasheet, from that datasheet or its link.
func (check *checker) checkFactionKeywords(where scope, catalogue *Catalogue) {
	for _, slug := range sortedKeys(catalogue.Datasheets) {
		if len(catalogue.Datasheets[slug].FactionKeywords) == 0 {
			check.report(where.at("datasheets/%s", slug), "a faction's datasheet has no Faction keyword")
		}
	}
	for _, slug := range sortedKeys(catalogue.DatasheetLinks) {
		link := catalogue.DatasheetLinks[slug]
		silent := &checker{dataset: check.dataset}
		datasheet := silent.linkedDatasheet(where, link)
		if datasheet != nil && linkHasNoFactionKeyword(*datasheet, link) {
			check.report(where.at("datasheetLinks/%s", slug), "neither the link nor %q adds a Faction keyword", link.Datasheet)
		}
	}
}

func linkHasNoFactionKeyword(datasheet Datasheet, link DatasheetLink) bool {
	return len(datasheet.FactionKeywords) == 0 && len(link.AddsFactionKeywords) == 0
}

// checkLibraryDatasheetsLinked is rule 14: a library datasheet fields no units by itself, so some faction links it.
func (check *checker) checkLibraryDatasheetsLinked() {
	linked := map[string]bool{}
	for _, catalogue := range check.dataset.Catalogues {
		for _, link := range catalogue.DatasheetLinks {
			linked[link.Datasheet] = true
		}
	}
	for _, catalogueID := range sortedKeys(check.dataset.Catalogues) {
		catalogue := check.dataset.Catalogues[catalogueID]
		if catalogue.Kind != CatalogueKindLibrary {
			continue
		}
		for _, slug := range sortedKeys(catalogue.Datasheets) {
			if !linked[catalogueID+"/"+slug] {
				check.report(scope{location: catalogue.fileName + "/datasheets/" + slug}, "no faction's datasheetLinks fields this library datasheet")
			}
		}
	}
}
