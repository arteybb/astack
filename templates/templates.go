// Package templates embeds the project templates that astack init copies.
package templates

import "embed"

// FS holds one directory per stack; "all:" keeps dotfiles such as
// .golangci.yml and .github.
//
//go:embed all:go
var FS embed.FS
