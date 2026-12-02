package mine

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search limits every read to the caller's own choices, whatever the filter asks.
func (p *Preference) Search(a crud.CurrentUser, filter *Preference, m *Module) ([]storage.Condition, error) {
	if a.UserID == "" {
		return nil, ErrNoUser
	}
	return []storage.Condition{storage.Eq(Preference_.UserId, a.UserID)}, nil
}
