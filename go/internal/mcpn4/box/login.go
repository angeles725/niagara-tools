package box

// LoginOnce logs cfg's user in to the station with exactly one BOX session request (make) of a
// client of its own, then closes that session. Nothing is retried, nothing is latched: the client
// has no OnAuthError, so a refusal (an AuthError for a 401 or 403) fails this call only. It is
// the one-shot check of n4_create_user's login_check: five refused logins lock an account.
func LoginOnce(cfg Config) error {
	c, err := New(cfg)
	if err != nil {
		return err
	}
	sid, err := c.Call(Channel, "make", obj())
	if err != nil {
		return err
	}
	c.sid = sid
	c.Close()
	return nil
}
