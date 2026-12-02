package mine

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
)

// Module keeps the preferences of the people of one tenant.
type Module struct {
	store crud.Store
}

// New connects the module to a database whose schema Migrate already created.
//
//	m, err := mine.New(d.DB, d.IDs, d.TenantID)
func New(db *orm.DB, ids model.IDGenerator, tenantID string) (*Module, error) {
	switch {
	case db == nil:
		return nil, ErrNoDB
	case ids == nil:
		return nil, ErrNoIDs
	case tenantID == "":
		return nil, ErrNoTenant
	}
	return &Module{store: orm.TenantStore(db, tenantID, ids)}, nil
}

// StorePreference is the tenant-sealed store of the preferences.
func (m *Module) StorePreference() crud.Store { return m.store }
