package mine

import "webtyp.com/model"

// DefaultGrants is what every signed-in person may do with this module: keep their own choices (the rules refuse
// anyone else's). appkit applies it to rbac.RoleAuthenticated, like the sign-in's own grants.
var DefaultGrants = []model.Grant{{
	Resource: model.Resource(PreferenceModel.Name),
	Actions:  model.Create | model.Read | model.Update | model.Delete,
}}
