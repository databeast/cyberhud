package ticker

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
)

// handleSet is "ticker set <text>": a JSON feed when the text starts with
// '[', otherwise '|'-separated lines. args are the words after "set".
func handleSet(args []string) string {
	if len(args) < 1 {
		return "ERR usage: ticker set <text>"
	}
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		source.SetText(nil)
		return "OK ticker lines=1"
	}
	if strings.HasPrefix(text, "[") {
		directives, err := source.ParseJSONFeed(text)
		if err != nil {
			return fmt.Sprintf("ERR %s", err.Error())
		}
		source.SetFeed(directives)
		return fmt.Sprintf("OK ticker lines=%d", len(source.FeedSnapshot()))
	}
	source.SetText(strings.Split(text, "|"))
	return fmt.Sprintf("OK ticker lines=%d", len(source.Snapshot()))
}

// handleGet is "ticker get": the current feed as JSON.
func handleGet([]string) string {
	serialized, err := source.SerializeFeed()
	if err != nil {
		return fmt.Sprintf("ERR %s", err.Error())
	}
	return "OK\n" + serialized
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "ticker",
		Title:    "Ticker",
		Category: "Data",
		Scope:    "any",
		Summary:  "Multi-style externally supplied text stream with color TFT, mono OLED, grayscale, and slow-refresh panel support.",
		Order:    70,
		Options:  policy.Options(),
	})
	policy.Register("Manage externally supplied ticker text and policy.")
}
