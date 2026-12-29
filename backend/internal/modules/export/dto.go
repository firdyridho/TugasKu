package export

type ScopeCountDTO struct {
	Scope string `json:"scope"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type CategoryCountDTO struct {
	CategoryName string `json:"category_name"`
	ColorHex     string `json:"color_hex"`
	Count        int    `json:"count"`
}

type ExportSummaryDTO struct {
	TotalRecords int                `json:"total_records"`
	Columns      []string           `json:"columns"`
	Scopes       []ScopeCountDTO    `json:"scopes"`
	Categories   []CategoryCountDTO `json:"categories"`
}

type CSVRow struct {
	Kategori      string
	Judul         string
	Sumber        string
	HariDeadline  string
	Jam           string
	TempatRuang   string
	Status        string
	Keterangan    string
	CategoryColor string
}
