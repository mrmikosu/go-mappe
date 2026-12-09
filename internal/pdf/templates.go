package pdf

// Kurzinfo template IDs mirror src/lib/kurzinfo-templates.ts
type TemplateMeta struct {
	ID    string
	Mode  string // bw | color
	Label string
	Hint  string
}

var KurzinfoTemplates = []TemplateMeta{
	{ID: "bw_minimal", Mode: "bw", Label: "Minimal", Hint: "Viel Weißraum, rundes SW-Porträt"},
	{ID: "bw_frame", Mode: "bw", Label: "Rahmen", Hint: "Doppelter Rand, Passbild mit Rahmen"},
	{ID: "bw_rule", Mode: "bw", Label: "Linie", Hint: "Leitlinie links, Foto bündig daran"},
	{ID: "bw_type", Mode: "bw", Label: "Typo", Hint: "Großer Titel, kleines Porträt darüber"},
	{ID: "bw_blocks", Mode: "bw", Label: "Blöcke", Hint: "Getrennte Flächen, eigener Fotoblock"},
	{ID: "bw_column", Mode: "bw", Label: "Spalte", Hint: "Schmale Grauleiste, offene Kanten"},
	{ID: "bw_horizon", Mode: "bw", Label: "Horizont", Hint: "Feine Linie unter dem Kopf"},
	{ID: "bw_grid", Mode: "bw", Label: "Raster", Hint: "Dezentes Raster ohne Außenrahmen"},
	{ID: "bw_ink", Mode: "bw", Label: "Tinte", Hint: "Starke Typo, kleiner Akzentpunkt"},
	{ID: "bw_folio", Mode: "bw", Label: "Folio", Hint: "Weiches Grau-Kopfband"},
	{ID: "color_editorial", Mode: "color", Label: "Editorial", Hint: "Ink-Kopf, Porträt mit Lime-Ring"},
	{ID: "color_signal", Mode: "color", Label: "Signal", Hint: "Lime-Kopf, Porträt im Balken"},
	{ID: "color_stage", Mode: "color", Label: "Stage", Hint: "Foto als Bühne, oranger Streifen"},
	{ID: "color_nord", Mode: "color", Label: "Nord", Hint: "Navy-Rahmen, ruhiges Raster"},
	{ID: "color_studio", Mode: "color", Label: "Studio", Hint: "Sandiger Look, Foto als Polaroid"},
	{ID: "color_coral", Mode: "color", Label: "Koralle", Hint: "Warmes Koralle-Band, heller Grund"},
	{ID: "color_moss", Mode: "color", Label: "Moos", Hint: "Gedämpftes Grün, linker Akzent"},
	{ID: "color_slate", Mode: "color", Label: "Schiefer", Hint: "Schieferblau, Raster ohne Rahmen"},
	{ID: "color_sunset", Mode: "color", Label: "Sunset", Hint: "Warmer Streifen, cremiger Grund"},
	{ID: "color_paper", Mode: "color", Label: "Papier", Hint: "Warmes Papier, Lime-Detail"},
	{ID: "color_clean", Mode: "color", Label: "Clean", Hint: "Weiß, Navy-Typo, quadratisches Foto"},
	{ID: "color_executive", Mode: "color", Label: "Executive", Hint: "Dunkler Grund, Gold-Akzente"},
	{ID: "color_factsheet", Mode: "color", Label: "Fact-Sheet", Hint: "Navy-Kopf, Teal/Orange-Badges"},
	{ID: "color_sidebar", Mode: "color", Label: "Sidebar", Hint: "Cream, Navy-Leiste, rundes Foto"},
	{ID: "color_urban", Mode: "color", Label: "Urban", Hint: "Neon-Akzente, Skill-Pills"},
}

func TemplatesForMode(mode string) []TemplateMeta {
	if mode != "bw" {
		mode = "color"
	}
	var out []TemplateMeta
	for _, t := range KurzinfoTemplates {
		if t.Mode == mode {
			out = append(out, t)
		}
	}
	return out
}

func IsKurzinfoTemplate(id string) bool {
	for _, t := range KurzinfoTemplates {
		if t.ID == id {
			return true
		}
	}
	return false
}

func ResolveTemplate(mode, templateID string) (string, string) {
	if mode != "bw" && mode != "color" {
		mode = "color"
	}
	if IsKurzinfoTemplate(templateID) {
		for _, t := range KurzinfoTemplates {
			if t.ID == templateID && t.Mode == mode {
				return mode, templateID
			}
		}
	}
	fallback := TemplatesForMode(mode)
	if len(fallback) == 0 {
		return mode, "color_editorial"
	}
	return mode, fallback[0].ID
}

func TemplateLabel(id string) string {
	for _, t := range KurzinfoTemplates {
		if t.ID == id {
			return t.Label
		}
	}
	return id
}
