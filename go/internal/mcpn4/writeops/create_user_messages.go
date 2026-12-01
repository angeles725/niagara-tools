package writeops

// The refusals and notes of n4_create_user. Each is a fixed text; none holds the password, a
// length of it, a hash, a prefix or an echo: a password refusal names the rule that failed and the
// number the rule requires.
const (
	msgUserScope = "n4_create_user needs a --write-scope entry that is exactly station:|slot:/Services/UserService: " +
		"a broader entry such as station:|slot:/ or station:|slot:/Services does not qualify, because creating an " +
		"account changes who may log in"
	msgUserNoSource = "n4_create_user has no password source: start the server with --password-env-prefix PREFIX " +
		"and/or --secret-dir DIR (the password is never an argument)"
	msgUserHTTP = "n4_create_user refuses a station URL that is not https:// (the password would travel in " +
		"clear), also under --allow-http-for-tests"
	msgUserInsecureTLS = "n4_create_user refuses a station that is on --insecure-tls (its certificate is not " +
		"verified, so the password could go to an impostor): start the server with --allow-insecure-tls-passwords " +
		"to allow it"
	msgUserSources = "give exactly one of password_env (the name of an environment variable of the server " +
		"process) and password_file (a file name in the operator's secret directory)"
	msgUserRoles  = "roles must be a list of role ids (strings without a comma)"
	msgUserExists = "user %s already exists under Services/UserService: the station would add the new user under " +
		"another name; choose another name"
	msgUserService = "station:|slot:/Services/UserService is a %s, not a UserService: nothing to create a user in"
	msgUserNoRole  = "role %s does not exist under Services/RoleService (roles: %s)"
	msgUserRoleOff = "role %s is disabled under Services/RoleService: enable it first, or choose another role"
	msgUserNotHeld = "the session user may grant only the roles it holds, and it holds none of: %s (the station " +
		"refuses it with \"cannot set role\"); a session user that is a superuser may grant any role"
	msgUserHeldWhy = "the roles %s cannot be granted: the session user's own roles could not be checked (%s)"
	msgUserSchemes = "authentication_scheme %s is not a slot under Services/AuthenticationService/" +
		"authenticationSchemes (schemes: %s)"
	msgUserNotPwScheme = "authentication scheme %s is not a password scheme (its type is %s, and it has no " +
		"globalPasswordConfiguration): a user of a scheme without a password cannot be given one here"
	msgUserSchemeRead = "Services/AuthenticationService/authenticationSchemes could not be read (%s), so the " +
		"scheme and its password strength rule are unknown"
	msgUserRuleRead = "the password strength rule of scheme %s could not be read (%s): the station would still " +
		"check it at the write, but a refusal after the token is a spent token"
	msgUserLoginScheme = "login_check needs an HTTP Basic password scheme (the kit's client logs in with Basic), " +
		"and authentication scheme %s is a %s"

	msgPwEnvName   = "password_env %s is refused: it must be the name of an environment variable (letters, digits, underscore)"
	msgPwEnvPrefix = "password_env %s is refused: its name does not start with a prefix the operator configured " +
		"(--password-env-prefix)"
	msgPwEnvCred   = "password_env %s is refused: it is a session credential variable"
	msgPwEnvUnset  = "password_env %s is not set, or is empty"
	msgPwSame      = "the password source holds the session's own password: choose another"
	msgPwNoDir     = "password_file is refused: the operator configured no --secret-dir"
	msgPwFileName  = "password_file %s is refused: it must be a file name inside the secret directory, not a path"
	msgPwFileRead  = "password_file %s cannot be read as a secret file (%s)"
	msgPwFileKind  = "password_file %s is refused: it is %s, not a regular file"
	msgPwFileLoose = "password_file %s is refused: it %s; make it private with `chmod 600` yourself (the server " +
		"never changes a file's mode)"
	msgPwFileLong  = "password_file %s is refused: it holds more than 4096 bytes"
	msgPwFileLinks = "password_file %s is refused: it has more than one hard link (another name can change what it holds)"
	msgPwDirNow    = "password_file %s is refused: the secret directory no longer passes its check: %s"
	msgPwEmpty     = "the password is empty"
	msgPwUTF8      = "the password is not valid UTF-8"
	msgPwNUL       = "the password holds a NUL"
	msgPwBlank     = "the password is refused: it is only whitespace, or has leading or trailing whitespace"
	msgPwControl   = "the password is refused: it holds a control character"

	msgPwMin     = "the password does not meet the station's strength rule: it needs at least %d characters"
	msgPwMax     = "the password does not meet the station's strength rule: it may have at most %d characters"
	msgPwLower   = "the password does not meet the station's strength rule: it needs at least %d lower case letters"
	msgPwUpper   = "the password does not meet the station's strength rule: it needs at least %d upper case letters"
	msgPwDigits  = "the password does not meet the station's strength rule: it needs at least %d digits"
	msgPwSpecial = "the password does not meet the station's strength rule: it needs at least %d special characters"

	noteUserCreated = "the user is added disabled, its password is set, then it is enabled: a failure after the add " +
		"leaves it disabled and the batch in-doubt, and the reply says how to remove it"
	noteUserDisabled = "enabled=false: the user stays disabled; no enable op is sent"
	noteUserSuper    = "a role of this user grants super: the new account is a superuser"
	noteUserLogin    = "login_check: after a verified read-back, one HTTP Basic login of the new user is tried, never retried"
	noteUserPassword = "the password is read from %s %s and sent only after the token is accepted; it is shown nowhere"

	msgUserUnread  = "cannot roll back user %s: %s could not be read (%s), so what the user holds now is unknown"
	msgUserChanged = "cannot roll back user %s: it no longer reads as batch %s made it (%s): change it back, or " +
		"remove it by hand"
	msgUserLastSuper = "user %s is the only user that holds a role that grants super: the station refuses to remove " +
		"it, and so does this rollback; give another user such a role first"
	msgUserRollNote = "removing a user does not remove its login records from the security history"

	msgUserPartialZero = "User %[1]s may or may not have been created by op 1: if it was, it is DISABLED and has no " +
		"password set. Inspect Services/UserService before retrying; " + msgUserFinish
	msgUserPartialOne = "User %[1]s was created and is DISABLED: its password was not set and it was not enabled. " +
		msgUserFinish
	msgUserPartialTwo = "User %[1]s was created and its password was set, but it is still DISABLED (the enable did not " +
		"complete). " + msgUserFinish
	msgUserRenamed = "User %[1]s was added instead of %[2]s (the station renames a user whose name is taken): it is " +
		"DISABLED and no password was sent, and ops 2 and 3 were not sent because they name %[2]s, which is another " +
		"user; remove it with n4_remove_component (station:|slot:/Services/UserService/%[3]s) and retry"
	// insecureEnvironment is what the station says when a password reaches it over a connection it does
	// not trust; msgUserInsecureEnv is the outcome the reply names.
	insecureEnvironment = "Tried to decode a security-sensitive value in an insecure environment"
	msgUserInsecureEnv  = "The station refused the password over this connection (typical behind a TLS-terminating " +
		"proxy, or with requireHttpsForPasswords set on Services/WebService). User %[1]s was created and is " +
		"DISABLED without a password: remove it with n4_remove_component " +
		"(station:|slot:/Services/UserService/%[2]s), then connect to the station directly or change that setting"
	msgUserFinish = "n4_rollback refuses an in-doubt batch, so remove the user with n4_remove_component " +
		"(station:|slot:/Services/UserService/%[2]s) or finish it by hand with n4_set_slot"
)
