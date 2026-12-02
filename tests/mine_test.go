package preferences_test

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/orm"
	"webtyp.com/preferences"
	"webtyp.com/preferences/mine"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

func noop() {}

type ids struct{ n int }

func (g *ids) NewID() string { g.n++; return string(rune('a' + g.n)) }

func newMine(t *testing.T) *mine.Module {
	t.Helper()
	m, err := mine.New(orm.New(mem.New()), &ids{}, "t1")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func readAll(t *testing.T, caller router.Caller) []preferences.Saved {
	t.Helper()
	var got []preferences.Saved
	var gotErr error
	mine.Read(caller, func(saved []preferences.Saved, err error) { got, gotErr = saved, err })
	if gotErr != nil {
		t.Fatal(gotErr)
	}
	return got
}

func TestMine_SaveCreatesChangesAndForgets(t *testing.T) {
	m := newMine(t)
	ana := crud.LoopbackActingAs(nil, "ana", m)
	var refused []any
	s := mine.Saver(ana, "ana", func(v ...any) { refused = append(refused, v...) })

	s.Save("theme", "dark", noop)
	s.Save("theme", "light", noop)
	s.Save("language", "en", noop)
	got := readAll(t, ana)
	if len(got) != 2 {
		t.Fatalf("want 2 choices, got %d: %v", len(got), got)
	}
	for _, g := range got {
		if g.Name == "theme" && g.Value != "light" {
			t.Fatalf("theme = %q, want the last value saved, light", g.Value)
		}
	}
	s.Forget("theme", noop)
	s.Forget("never-saved", noop)
	if got := readAll(t, ana); len(got) != 1 || got[0].Name != "language" {
		t.Fatalf("after Forget want only language, got %v", got)
	}
	if len(refused) != 0 {
		t.Fatalf("nothing should be refused: %v", refused)
	}
}

func TestMine_NobodyTouchesAnothersChoices(t *testing.T) {
	m := newMine(t)
	ana := crud.LoopbackActingAs(nil, "ana", m)
	mine.Saver(ana, "ana", nil).Save("theme", "dark", noop)

	beto := crud.LoopbackActingAs(nil, "beto", m)
	if got := readAll(t, beto); len(got) != 0 {
		t.Fatalf("beto must not read ana's choices, got %v", got)
	}
	var refused []any
	forged := mine.Saver(beto, "ana", func(v ...any) { refused = append(refused, v...) }) // beto claims ana's rows
	forged.Save("theme", "light", noop)
	forged.Forget("theme", noop)
	if len(refused) == 0 {
		t.Fatal("beto writing ana's choice must be refused")
	}
	got := readAll(t, ana)
	if len(got) != 1 || got[0].Value != "dark" {
		t.Fatalf("ana's choice must be untouched, got %v", got)
	}
}

func TestMine_SignedOutReadsNothing(t *testing.T) {
	var gotErr error
	mine.Read(crud.Loopback(nil, newMine(t)), func(_ []preferences.Saved, err error) { gotErr = err })
	if gotErr == nil {
		t.Fatal("a read without a signed-in person must be refused")
	}
}
