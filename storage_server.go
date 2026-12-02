//go:build !wasm

package preferences

// Outside a browser (a page drawn on the server, a tool) there is no device and no person to remember: nothing is
// kept, so every preference reads as not chosen and the app's own default applies.

func read(string) []string { return nil }

func write(string, []string) error { return nil }
