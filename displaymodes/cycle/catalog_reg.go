package cycle

import "github.com/databeast/cyberhud/display/catalog"

func init() {
	catalog.Register(catalog.Definition{
		ID:       ModeID,
		Title:    "Cycle",
		Category: "Meta",
		Summary:  "Auto-cycles through configured display modes, or a named scene of them, on one or more regions at a configurable interval.",
		Order:    90,
		Options:  policy.Options(),
		Actions:  actions,
	})
	policy.Register("Query or set cycle mode configuration.")
}
