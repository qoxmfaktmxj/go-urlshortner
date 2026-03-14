package web

import "embed"

//go:embed templates/*.tmpl static/*
var Files embed.FS
