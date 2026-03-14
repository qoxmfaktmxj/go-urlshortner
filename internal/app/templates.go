package app

import (
	"fmt"
	"html/template"
	"strings"
	"time"

	"shortlink/web"
)

func loadTemplates(baseURL string) (*template.Template, error) {
	funcMap := template.FuncMap{
		"formatTime": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return t.Local().Format("2006-01-02 15:04:05")
		},
		"shortURL": func(code string) string {
			return joinURL(baseURL, "/r/"+code)
		},
	}

	tmpl, err := template.New("root").Funcs(funcMap).ParseFS(web.Files, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return tmpl, nil
}

func joinURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}
