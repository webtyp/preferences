package mine

import "webtyp.com/crud"

// Update changes the value of a choice of the caller; another person's row answers ErrNotYours.
func (next *Preference) Update(a crud.CurrentUser, tx crud.Tx, old *Preference, fields []string, m *Module) (crud.RuleAnswer, error) {
	if err := owns(a, old.UserId); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyWithoutPublishing(), nil
}
