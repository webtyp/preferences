package mine

import "webtyp.com/crud"

// Delete drops a choice of the caller; another person's row answers ErrNotYours.
func (p *Preference) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := owns(a, p.UserId); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyWithoutPublishing(), nil
}
