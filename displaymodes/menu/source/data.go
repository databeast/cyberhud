package source

// MenuSnapshot captures the state needed by all menu styles for rendering.
// Items are the menu entry strings, already resolved (a power entry waiting
// for its confirming press shows its prompt), Cursor is the highlighted index,
// TopRow is the first visible row for scroll windowing.
type MenuSnapshot struct {
	Items  []string
	Cursor int
	TopRow int
}

// Note is a message one entry shows in place of its label: a power entry's
// confirmation prompt, or the report that its action failed.
type Note struct {
	Row  int // the entry's index; NoNote for none
	Text string
}

// NoNote is a menu with no entry showing a note.
var NoNote = Note{Row: -1}

// BuildData returns the menu snapshot consumed by styles, with note's entry
// showing its text instead of its label.
func BuildData(entries []Entry, cursor, topRow int, note Note) MenuSnapshot {
	items := Labels(entries)
	if note.Row >= 0 && note.Row < len(items) && note.Text != "" {
		items[note.Row] = note.Text
	}
	return MenuSnapshot{
		Items:  items,
		Cursor: cursor,
		TopRow: topRow,
	}
}
