// Package preferences keeps the small choices people make in an app (the theme, the language, a menu pinned open)
// and says whose they are. A choice is either the person's, and follows them to any device once they sign in, or
// this device's, and stays with the screen it was made on. Nothing sensitive is a preference: everything here is
// stored where any script of the page can read it.
//
//	var Theme      = preferences.OfThePerson("theme")
//	var MenuPinned = preferences.OfThisDevice("menu-pinned")
//
//	value, ok := Theme.Get() // ok is false when nobody chose: the app's own default applies
//	err := Theme.Set("dark")
//	err = Theme.Forget()
//
// The package only uses the browser's storage. Who keeps a person's choices on the server is plugged in by the app
// shell when someone signs in (SaveWith, Fill) and unplugged when they leave (ForgetPerson): a component never
// knows about sessions or servers.
package preferences

import "webtyp.com/fmt"

// PersonEntry is the localStorage entry that keeps the signed-in person's choices, one "name=value" per line:
// what a tool that inspects the browser reads (webtyp.com/apptest checks it is gone after signing out).
const PersonEntry = "webtyp-person"

// The browser keeps each other scope in one entry, one "name=value" per line.
const (
	deviceEntry = "webtyp-device"
	lineBreak   = "\n"
	equalsSign  = "="
	partJoin    = "/"
)

var (
	errName  = fmt.Err("preferences: a name is needed, without '=' or line breaks")
	errValue = fmt.Err("preferences: the value must fit on one line")
)

// Language is the language a person chose (a code of lang.Offered()). The language picker writes it and the app
// shell applies it before drawing the page, so both name the same preference.
var Language = OfThePerson("language")

// Preference is one choice and whose it is. Declare it once, in a package variable, next to the code that uses it.
type Preference struct {
	name   string
	person bool
}

// OfThePerson declares a choice that belongs to the person signed in: it reaches the server through the app shell
// and appears on any device they sign in on. Before anyone signs in it lives only in this browser, and it is erased
// when the person signs out, so the next person never sees it.
func OfThePerson(name string) Preference { return Preference{name: name, person: true} }

// OfThisDevice declares a choice that belongs to this screen (a menu pinned open on a wide monitor): it never leaves
// the browser and survives signing out.
func OfThisDevice(name string) Preference { return Preference{name: name} }

// For is the same choice kept separately for one part of the app, such as one per screen.
//
//	var WelcomeSeen = preferences.OfThePerson("welcome-seen")
//	seen, _ := WelcomeSeen.For(m.ModelName()).Get()
func (p Preference) For(part string) Preference {
	return Preference{name: p.name + partJoin + part, person: p.person}
}

// Name is the preference's name, as Saved and Saver carry it.
func (p Preference) Name() string { return p.name }

// Get returns the value chosen; ok is false when nothing was chosen or the browser keeps nothing (outside a
// browser, or storage refused): the app's own default applies.
func (p Preference) Get() (value string, ok bool) {
	return lookup(read(p.entry()), p.name)
}

// Set keeps value. A person's choice is also handed to the Saver the app shell plugged in, if someone is signed in.
func (p Preference) Set(value string) error {
	if !validName(p.name) {
		return errName
	}
	if fmt.Contains(value, lineBreak) {
		return errValue
	}
	if err := write(p.entry(), with(read(p.entry()), p.name, value)); err != nil {
		return err
	}
	if p.person && saver != nil {
		pending++
		saver.Save(p.name, value, finished)
	}
	return nil
}

// Forget drops the choice: the app's own default applies again.
func (p Preference) Forget() error {
	if err := write(p.entry(), without(read(p.entry()), p.name)); err != nil {
		return err
	}
	if p.person && saver != nil {
		pending++
		saver.Forget(p.name, finished)
	}
	return nil
}

func (p Preference) entry() string {
	if p.person {
		return PersonEntry
	}
	return deviceEntry
}

// Saved is one choice of the signed-in person as the server keeps it.
type Saved struct {
	Name  string
	Value string
}

// Saver keeps a signed-in person's choices on the server. It answers later, calling done once the server answered
// (or could not): a choice already shows from the browser's copy, so a failure is the Saver's to report.
type Saver interface {
	Save(name, value string, done func())
	Forget(name string, done func())
}

var (
	saver   Saver
	pending int      // choices handed to the Saver that have not reached the server yet
	waiting []func() // what WhenSaved runs once pending is back to zero
)

// WhenSaved runs next once every choice on its way to the server got there; at once when none is. A page that
// reloads right after a Set waits for it, or the reload cancels the save and the server keeps the old choice.
//
//	_ = preferences.Language.Set("en")
//	preferences.WhenSaved(func() { dom.Navigate("") })
func WhenSaved(next func()) {
	if pending == 0 {
		next()
		return
	}
	waiting = append(waiting, next)
}

func finished() {
	pending--
	if pending > 0 {
		return
	}
	run := waiting
	waiting = nil
	for _, next := range run {
		next()
	}
}

// SaveWith plugs in who keeps the signed-in person's choices; the app shell calls it once the person is known.
func SaveWith(s Saver) { saver = s }

// Fill replaces this browser's copy of the person's choices with what the server keeps for them, so they appear on
// any device they sign in on.
func Fill(saved []Saved) error {
	var b []string
	for _, s := range saved {
		if !validName(s.Name) || fmt.Contains(s.Value, lineBreak) {
			continue // the server only keeps what Set accepted
		}
		b = with(b, s.Name, s.Value)
	}
	return write(PersonEntry, b)
}

// ForgetPerson erases the person's choices from this browser and unplugs the Saver: the app shell calls it when
// the person signs out, so whoever comes next sees the app's defaults. This device's choices stay.
func ForgetPerson() error {
	saver = nil
	return write(PersonEntry, nil)
}

func lookup(lines []string, name string) (string, bool) {
	prefix := name + equalsSign
	for _, l := range lines {
		if fmt.HasPrefix(l, prefix) {
			return l[len(prefix):], true
		}
	}
	return "", false
}

func with(lines []string, name, value string) []string {
	return append(without(lines, name), name+equalsSign+value)
}

func without(lines []string, name string) []string {
	prefix := name + equalsSign
	out := lines[:0:0]
	for _, l := range lines {
		if !fmt.HasPrefix(l, prefix) {
			out = append(out, l)
		}
	}
	return out
}

func validName(name string) bool {
	return name != "" && !fmt.Contains(name, equalsSign) && !fmt.Contains(name, lineBreak)
}
