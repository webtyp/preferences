// Package migrate creates the table of the people's preferences. appkitc adds it to every app with a sign-in.
package migrate

import (
	"webtyp.com/ddl"
	"webtyp.com/preferences/mine"
)

// Migrate reconciles the preference table.
func Migrate(conn ddl.Execer, compiler ddl.Compiler) error {
	return ddl.New(conn, compiler).Sync(&mine.Preference{})
}
