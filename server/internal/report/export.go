package report

// Regulator exports (docs/pro/design-regulator-export.md) are part of the commercial edition; the
// open edition lists no formats. The types are shared so the API is the same in both editions.

// ExportRequest selects an export.
type ExportRequest struct {
	Format     string
	Enterprise string
	From, To   string
	Units      []string
}

// ExportFile is a finished export in a temporary file; the caller removes it.
type ExportFile struct {
	Path, Name, SHA256 string
	Size               int64
}

// ExportFormat describes a format for the user.
type ExportFormat struct {
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	Status    string   `json:"status"`
	Provinces []string `json:"provinces"`
	Local     bool     `json:"local"` // the enterprise is in one of the provinces
}
