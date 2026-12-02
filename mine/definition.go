package mine

import "webtyp.com/model"

// Definition is the module that keeps each signed-in person's preferences. appkit builds it on its own when the app
// has a sign-in, like the sign-in itself: the app lists no module for it.
var Definition = model.ModuleDefinition{
	Name:     "preferences",
	Entities: []model.Definition{PreferenceModel},
}

// PreferenceModel is one choice of one person: the key is the person and the preference's name, so a person has
// one value per preference. Every rule checks the row is the caller's: nobody reads or writes another person's.
var PreferenceModel = model.Definition{
	Name:  "preference",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.AddMyBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "user_id", Type: model.Text(), DB: &model.FieldDB{PK: true}, NotNull: true},
		{Name: "name", Type: model.Text(), DB: &model.FieldDB{PK: true}, NotNull: true,
			Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_', '.', '/'}, Minimum: 1, Maximum: 120}},
		{Name: "value", Type: model.Text(), OmitEmpty: true,
			Permitted: model.Permitted{Letters: true, Tilde: true, Numbers: true, Spaces: true, Extra: []rune{'-', '_', '.', '/', ':', ',', '#'}, Maximum: 500}},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
	},
}

// Errors a rule answers.
const (
	ErrNotYours model.Forbidden = "preferences: that preference is not yours"
	ErrNoUser   model.Invalid   = "preferences: nobody is signed in"
	ErrNoDB     model.Invalid   = "preferences: database is required"
	ErrNoIDs    model.Invalid   = "preferences: id generator is required"
	ErrNoTenant model.Invalid   = "preferences: tenant is required"
)
