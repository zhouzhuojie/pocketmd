package render

//go:generate bash ../scripts/gen_assets.sh

import (
	"embed"
	"errors"
	"path"
)

//go:embed static/*
var staticFS embed.FS

var contentTypes = map[string]string{
	".css": "text/css; charset=utf-8",
	".js":  "application/javascript; charset=utf-8",
}

// Static returns the content and content-type for a static file.
func Static(filename string) (content string, contentType string, err error) {
	filepath := path.Join("static", filename)
	data, err := staticFS.ReadFile(filepath)
	if err != nil {
		return "", "", errors.New("file not found")
	}

	ext := path.Ext(filename)
	contentType = contentTypes[ext]
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}

	return string(data), contentType, nil
}
