package main

import "github.com/databeast/cyberhud/buildtools/internal/fetch"

// repos are the upstream font repositories -clone accepts, each pinned to the
// commit the generated fonts come from. Moving a pin changes the generated
// fonts, so it is a reviewed change.
var repos = map[string]fetch.Repo{
	"spleen":   {URL: "https://github.com/fcambus/spleen.git", Commit: "64aa9c9e106206d4b37d132d1dc6ee4336bf917e"},
	"terminus": {URL: "https://github.com/mikebeaton/terminus-font-4.49.1.git", Commit: "8a2dd49b9a93d0b0a2c192c7961829ae3394a8d6"},
}

// downloads are the URLs -download accepts, with the sha256 of each file.
var downloads = map[string]string{
	"https://github.com/the-moonwitch/Cozette/releases/download/v.1.30.0/cozette.bdf": "8d740166af3a14053773ac7a8846bf288c8818a44f73ab28d4725d91b03a5639",
}
