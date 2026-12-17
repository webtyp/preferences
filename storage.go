package preferences

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
)

// The device keeps each preference in its localStorage. Outside a browser (a page drawn on the server, a tool) there
// is no device and no person to remember: nothing is kept, so every preference reads as not chosen and the app's own
// default applies.

// read is the entry's lines; none when the device keeps nothing.
func read(entry string) []string {
	if !dom.LocalStorageAvailable() {
		return nil
	}
	raw, _ := dom.LocalStorageGet(entry) // a storage the browser refuses reads as empty: nothing chosen
	if raw == "" {
		return nil
	}
	var lines []string
	for _, l := range fmt.Convert(raw).Split(lineBreak) {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// write keeps the entry's lines; none erases the entry. Where no device keeps them it keeps nothing.
func write(entry string, lines []string) error {
	if !dom.LocalStorageAvailable() {
		return nil
	}
	if len(lines) == 0 {
		return dom.LocalStorageDel(entry)
	}
	return dom.LocalStorageSet(entry, fmt.JoinSlice(lines, lineBreak))
}
