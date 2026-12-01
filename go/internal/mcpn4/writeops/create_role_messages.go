package writeops

// The refusals and notes of n4_create_role that come before a token (and the two rollback refusals
// that name a user or the last super role). Each is a fixed text.
const (
	msgRoleScope = "n4_create_role needs a --write-scope entry that is exactly station:|slot:/Services/RoleService: " +
		"a broader entry such as station:|slot:/ does not qualify, because creating a role changes who may do what"
	msgRoleAdmin = "role name %s is refused: the station does not accept the role name admin in any case; " +
		"choose another name"
	msgRoleExists = "role %s already exists under Services/RoleService: the station would add the new role under " +
		"another name; choose another name, or change the existing role with n4_set_slot"
	msgRoleService = "station:|slot:/Services/RoleService is a %s, not a RoleService: nothing to create a role in"

	msgPermsEmptyEntry = "permissions has an empty entry (a stray ';'?): write index=letters entries joined by ';', " +
		"for example 1=r;4=rw;5=r"
	msgPermsEntry  = "permissions entry %s is not index=letters (for example 1=r;4=rw;5=r)"
	msgPermsIndex  = "permissions entry %s: the category index must be a whole number from 1 to 2147483647"
	msgPermsLetter = "permissions entry %s: the permissions must be one or more of the letters r w i R W I"
	msgPermsTwice  = "permissions: category %s is listed twice"
	msgPermsSuper  = "permissions \"super\" gives the role every permission: only a session user who is a " +
		"superuser (holds a role that grants super) may create one; %s"

	noteRoleNormalized = "permissions are sent as %s (the entries ordered by category, the letters as r w i R W I)"
	noteRoleEmpty      = "the permissions map is empty: the role grants nothing"
	noteRoleSuper      = "the role grants every permission (super)"

	msgRoleHeld = "role %s is still listed in the roles of user %s: removing it changes those users. Take the role " +
		"off each of them first (a user made by n4_create_user goes away by rolling that batch back first), then " +
		"roll this batch back"
	msgRoleLastSuper = "role %s is the only role that grants super: the station refuses to remove it, and so " +
		"does this rollback; grant super through another role first"
	msgRoleUnread = "cannot roll back role %s: %s could not be read (%s), so whether a user holds it is unknown"
)
