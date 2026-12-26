// Package resources embeds the site content into the binary so the server
// doesn't depend on its working directory.
package resources

import "embed"

//go:embed content/*.json
var Content embed.FS
