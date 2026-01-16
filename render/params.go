package render

// ServerParams holds the server-side query parameters applied to the view.
type ServerParams struct {
	Filter  string
	Search  string
	Sort    string
	PerPage int
	Page    int
	Error   string
}
