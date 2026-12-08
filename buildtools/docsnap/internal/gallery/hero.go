package gallery

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	heroStartMarker = "<!-- snapshot-hero:start -->"
	heroEndMarker   = "<!-- snapshot-hero:end -->"
)

// heroGIF is a candidate animation for the top of a mode page.
type heroGIF struct {
	filename string
	tab      int
	width    int
	height   int
}

// parseHeroGIF parses a style GIF name like "color-fast-240x240.gif" or
// "color-fast-240x240-odometer.gif". Names without a capability prefix
// (widget demos, ad-hoc story GIFs) are not candidates.
func parseHeroGIF(filename string) (heroGIF, bool) {
	if !strings.HasSuffix(filename, ".gif") {
		return heroGIF{}, false
	}
	tab := capabilityTab(filename)
	if tab < 0 {
		return heroGIF{}, false
	}
	m := dimensionPattern.FindStringSubmatch(filename[len(capabilityTabs[tab].prefix):])
	if m == nil {
		return heroGIF{}, false
	}
	w, errW := strconv.Atoi(m[1])
	h, errH := strconv.Atoi(m[2])
	if errW != nil || errH != nil {
		return heroGIF{}, false
	}
	return heroGIF{filename: filename, tab: tab, width: w, height: h}, true
}

// pickHeroGIF returns the largest-resolution GIF among files. Ties go to
// the earlier capability tab (color-fast first), then to the plain style
// over a named variant (shorter name), then to filename order.
func pickHeroGIF(files []string) (heroGIF, bool) {
	var best heroGIF
	found := false
	for _, f := range files {
		g, ok := parseHeroGIF(f)
		if !ok {
			continue
		}
		if !found || heroBetter(g, best) {
			best, found = g, true
		}
	}
	return best, found
}

func heroBetter(a, b heroGIF) bool {
	if aa, ba := a.width*a.height, b.width*b.height; aa != ba {
		return aa > ba
	}
	if a.tab != b.tab {
		return a.tab < b.tab
	}
	if len(a.filename) != len(b.filename) {
		return len(a.filename) < len(b.filename)
	}
	return a.filename < b.filename
}

// GenerateHero returns the marker-wrapped hero block showing the largest
// GIF in files, or "" if there is none.
func GenerateHero(files []string, imgRelPath string) string {
	g, ok := pickHeroGIF(files)
	if !ok {
		return ""
	}
	style := strings.TrimSuffix(g.filename, ".gif")
	var sb strings.Builder
	sb.WriteString(heroStartMarker + "\n")
	sb.WriteString("<figure class=\"mode-hero\">\n")
	// Shown at twice native size (pixel-doubled), shrunk to the column if
	// that is wider.
	sb.WriteString(fmt.Sprintf("  <img src=\"%s%s\" alt=\"%s animation\" width=\"%d\" height=\"%d\" style=\"width:min(100%%,%dpx)\">\n",
		imgRelPath, g.filename, style, g.width, g.height, 2*g.width))
	sb.WriteString(fmt.Sprintf("  <figcaption>%s</figcaption>\n", style))
	sb.WriteString("</figure>\n")
	sb.WriteString(heroEndMarker + "\n")
	return sb.String()
}

// InjectHero places hero directly under the page's title and opening
// description paragraph, replacing an existing hero block if present. An
// empty hero removes any existing block. A page without an H1 is returned
// unchanged.
func InjectHero(pageContent, hero string) string {
	startIdx := strings.Index(pageContent, heroStartMarker)
	endIdx := strings.Index(pageContent, heroEndMarker)
	if startIdx >= 0 && endIdx >= startIdx {
		before := pageContent[:startIdx]
		after := strings.TrimPrefix(pageContent[endIdx+len(heroEndMarker):], "\n")
		if hero == "" {
			// Drop the blank line that separated the block from what follows.
			return before + strings.TrimPrefix(after, "\n")
		}
		return before + hero + after
	}
	if hero == "" {
		return pageContent
	}

	lines := strings.SplitAfter(pageContent, "\n")
	i := 0
	for i < len(lines) && !strings.HasPrefix(lines[i], "# ") {
		i++
	}
	if i == len(lines) {
		return pageContent
	}
	i++ // past the title
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	// Past the description paragraph, unless the title is followed directly
	// by a heading.
	if i < len(lines) && !strings.HasPrefix(lines[i], "#") {
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			i++
		}
	}

	head := strings.Join(lines[:i], "")
	tail := strings.Join(lines[i:], "")
	if !strings.HasSuffix(head, "\n") {
		head += "\n"
	}
	if !strings.HasSuffix(head, "\n\n") {
		head += "\n"
	}
	tail = strings.TrimLeft(tail, "\n")
	return head + hero + "\n" + tail
}
