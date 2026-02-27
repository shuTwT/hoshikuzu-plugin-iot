package main

import (
	"embed"
)

//go:embed assets/console/*
var assetsFS embed.FS
