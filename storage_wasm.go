//go:build wasm

package preferences

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
)

// read is the entry's lines; none when the browser keeps nothing.
func read(entry string) []string {
	raw, err := dom.LocalStorageGet(entry)
	if err != nil || raw == "" {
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

// write keeps the entry's lines; none erases the entry.
func write(entry string, lines []string) error {
	if len(lines) == 0 {
		return dom.LocalStorageDel(entry)
	}
	return dom.LocalStorageSet(entry, fmt.JoinSlice(lines, lineBreak))
}
