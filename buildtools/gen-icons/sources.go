package main

import (
	"path/filepath"

	"github.com/databeast/cyberhud/buildtools/internal/fetch"
)

// materialCommit is the google/material-design-icons commit the icons come
// from. Moving it changes the generated icon font, so it is a reviewed change.
const materialCommit = "10ecc14790612ca8fd164e3f4ffe9c16fc50d5b7"

const materialBase = "https://raw.githubusercontent.com/google/material-design-icons/" + materialCommit + "/variablefont/"

var (
	materialTTF = fetch.File{
		URL:    materialBase + "MaterialSymbolsOutlined%5BFILL,GRAD,opsz,wght%5D.ttf",
		SHA256: "f7837ba8573d9a7a74931618ced8307bc81f96d49af296bf6c8052c772ed5282",
	}
	materialCodepoints = fetch.File{
		URL:    materialBase + "MaterialSymbolsOutlined%5BFILL,GRAD,opsz,wght%5D.codepoints",
		SHA256: "a7404d9e5a1b63f496cf05ace45d386075886b5a7f123fba9f29527cb6006fde",
	}
)

// fetchSources puts the pinned codepoints and TTF in the icon cache and
// returns their paths.
func fetchSources() (codepoints, ttf string, err error) {
	dir, err := fetch.Cache("icons")
	if err != nil {
		return "", "", err
	}
	codepoints = filepath.Join(dir, "codepoints")
	ttf = filepath.Join(dir, "MaterialSymbolsOutlined.ttf")
	if err := fetch.Get(materialCodepoints, codepoints); err != nil {
		return "", "", err
	}
	if err := fetch.Get(materialTTF, ttf); err != nil {
		return "", "", err
	}
	return codepoints, ttf, nil
}
