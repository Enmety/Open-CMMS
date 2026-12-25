package web

import "embed"

//go:embed static/* openapi.yaml templates/* locales/*
var FS embed.FS
