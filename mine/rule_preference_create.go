package mine

import "webtyp.com/crud"

// Create keeps a choice of the caller: the row must name the caller as its person. A person's choices are nobody
// else's news, so nothing is announced.
func (p *Preference) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := owns(a, p.UserId); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyWithoutPublishing(), nil
}

// owns refuses a row of another person; an unknown caller owns nothing.
func owns(a crud.CurrentUser, userID string) error {
	if a.UserID == "" {
		return ErrNoUser
	}
	if userID != a.UserID {
		return ErrNotYours
	}
	return nil
}
