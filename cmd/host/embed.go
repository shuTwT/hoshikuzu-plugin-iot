package main

import (
	"embed"
	"io/fs"
)

//go:embed assets/*
var assetsFS embed.FS

func getAssetsFS() (fs.FS, error) {
	return fs.Sub(assetsFS, "assets")
}
