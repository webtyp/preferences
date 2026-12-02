//go:build wasm

package preferences_test

import (
	"testing"

	"webtyp.com/preferences"
)

// recordSaver answers at once unless hold is set: then each answer waits in held until the test releases it.
type recordSaver struct {
	saved, forgot []string
	hold          bool
	held          []func()
}

func (r *recordSaver) Save(name, value string, done func()) {
	r.saved = append(r.saved, name+"="+value)
	r.answer(done)
}

func (r *recordSaver) Forget(name string, done func()) {
	r.forgot = append(r.forgot, name)
	r.answer(done)
}

func (r *recordSaver) answer(done func()) {
	if r.hold {
		r.held = append(r.held, done)
		return
	}
	done()
}

var (
	theme      = preferences.OfThePerson("theme")
	menuPinned = preferences.OfThisDevice("menu-pinned")
	welcome    = preferences.OfThePerson("welcome-seen")
)

func clean(t *testing.T) {
	t.Helper()
	_ = preferences.ForgetPerson()
	_ = menuPinned.Forget()
}

func TestPreference_SetGetForget(t *testing.T) {
	clean(t)
	if _, ok := theme.Get(); ok {
		t.Fatal("nothing chosen yet: the app's default applies")
	}
	if err := theme.Set("dark"); err != nil {
		t.Fatal(err)
	}
	if v, ok := theme.Get(); !ok || v != "dark" {
		t.Fatalf("Get = %q %v, want dark", v, ok)
	}
	if err := theme.Forget(); err != nil {
		t.Fatal(err)
	}
	if _, ok := theme.Get(); ok {
		t.Fatal("after Forget the app's default applies again")
	}
}

func TestPreference_SignOutErasesThePersonOnly(t *testing.T) {
	clean(t)
	_ = theme.Set("dark")
	_ = menuPinned.Set("1")
	if err := preferences.ForgetPerson(); err != nil {
		t.Fatal(err)
	}
	if _, ok := theme.Get(); ok {
		t.Fatal("the next person must not see the previous person's theme")
	}
	if v, ok := menuPinned.Get(); !ok || v != "1" {
		t.Fatal("this device's choice survives signing out")
	}
}

func TestPreference_OnlyThePersonsChoicesReachTheServer(t *testing.T) {
	clean(t)
	r := &recordSaver{}
	preferences.SaveWith(r)
	_ = theme.Set("dark")
	_ = menuPinned.Set("1")
	_ = theme.Forget()
	if len(r.saved) != 1 || r.saved[0] != "theme=dark" || len(r.forgot) != 1 || r.forgot[0] != "theme" {
		t.Fatalf("saved %v forgot %v: only the person's choices go to the server", r.saved, r.forgot)
	}
	_ = preferences.ForgetPerson()
	_ = theme.Set("light")
	if len(r.saved) != 1 {
		t.Fatal("after signing out nothing reaches the previous person's Saver")
	}
}

func TestPreference_FillShowsTheServersChoices(t *testing.T) {
	clean(t)
	_ = theme.Set("dark") // chosen before signing in
	err := preferences.Fill([]preferences.Saved{{Name: "theme", Value: "light"}, {Name: "welcome-seen/patients", Value: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := theme.Get(); v != "light" {
		t.Fatalf("theme = %q, want the person's own, light", v)
	}
	if v, ok := welcome.For("patients").Get(); !ok || v != "1" {
		t.Fatal("a choice kept per part must come back per part")
	}
	if _, ok := welcome.For("agenda").Get(); ok {
		t.Fatal("another part has its own choice")
	}
}

func TestPreference_RefusesALineBreak(t *testing.T) {
	clean(t)
	if err := theme.Set("dark\nlanguage=fr"); err == nil {
		t.Fatal("a value with a line break must be refused")
	}
	if err := preferences.OfThePerson("a=b").Set("1"); err == nil {
		t.Fatal("a name with '=' must be refused")
	}
}

func TestPreference_WhenSavedWaitsForTheServer(t *testing.T) {
	clean(t)
	r := &recordSaver{hold: true}
	preferences.SaveWith(r)
	defer preferences.ForgetPerson()

	_ = preferences.Language.Set("en")
	_ = theme.Set("dark")
	reloaded := false
	preferences.WhenSaved(func() { reloaded = true })
	r.held[0]()
	if reloaded {
		t.Fatal("a reload must wait until every choice reached the server")
	}
	r.held[1]()
	if !reloaded {
		t.Fatal("once the server answered, the page may reload")
	}
	ran := false
	preferences.WhenSaved(func() { ran = true })
	if !ran {
		t.Fatal("with nothing on its way, WhenSaved runs at once")
	}
}
