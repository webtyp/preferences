package mine

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/preferences"
	"webtyp.com/router"
)

// The operations of the browser side. Nobody else names them (api-harness rule 11).
var (
	opRead   = router.Operation{Module: Definition.Name, Entity: PreferenceModel.Name, Action: model.Read}
	opCreate = router.Operation{Module: Definition.Name, Entity: PreferenceModel.Name, Action: model.Create}
	opUpdate = router.Operation{Module: Definition.Name, Entity: PreferenceModel.Name, Action: model.Update}
	opDelete = router.Operation{Module: Definition.Name, Entity: PreferenceModel.Name, Action: model.Delete}
)

// Read asks the server for the signed-in person's choices and hands them to done, ready for preferences.Fill.
//
//	mine.Read(caller, func(saved []preferences.Saved, err error) { … })
func Read(caller router.Caller, done func(saved []preferences.Saved, err error)) {
	var rows PreferenceList
	caller.Call(opRead, &crud.ReadArgs{}, &rows, func(err error) {
		if err != nil {
			done(nil, err)
			return
		}
		out := make([]preferences.Saved, 0, len(rows))
		for _, r := range rows {
			if r != nil {
				out = append(out, preferences.Saved{Name: r.Name, Value: r.Value})
			}
		}
		done(out, nil)
	})
}

// Saver keeps the choices of the person userID through caller; log receives what the server refused (the choice
// already shows from the browser's copy).
//
//	preferences.SaveWith(mine.Saver(caller, who.Id, app.Log))
func Saver(caller router.Caller, userID string, log func(...any)) preferences.Saver {
	return saver{caller: caller, userID: userID, log: log}
}

type saver struct {
	caller router.Caller
	userID string
	log    func(...any)
}

// Save changes the stored value, and creates the row the first time the person makes that choice.
func (s saver) Save(name, value string, done func()) {
	update := &crud.UpdateArgs{IDs: []string{s.key(name)}, Fields: []string{Preference_.Value}, Record: &Preference{Value: value}}
	s.caller.Call(opUpdate, update, nil, func(err error) {
		if model.KindOf(err) != model.ErrorNotFound {
			s.report(err)
			done()
			return
		}
		create := &crud.CreateArgs{Records: []model.Model{&Preference{UserId: s.userID, Name: name, Value: value}}}
		s.caller.Call(opCreate, create, &Preference{}, func(err error) {
			s.report(err)
			done()
		})
	})
}

// Forget drops the stored row; one that was never stored is already forgotten.
func (s saver) Forget(name string, done func()) {
	s.caller.Call(opDelete, &crud.DeleteArgs{IDs: []string{s.key(name)}}, nil, func(err error) {
		if model.KindOf(err) != model.ErrorNotFound {
			s.report(err)
		}
		done()
	})
}

func (s saver) key(name string) string { return model.JoinKey(s.userID, name) }

func (s saver) report(err error) {
	if err != nil && s.log != nil {
		s.log("preferences:", err)
	}
}
