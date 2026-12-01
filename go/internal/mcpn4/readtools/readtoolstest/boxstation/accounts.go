package boxstation

// AddAccount lets user log in to the station with password, as a user the station created would
// once its password is set.
func (st *Station) AddAccount(user, password string) {
	st.Do(func(*Station) { st.AddAccountLocked(user, password) })
}

// AddAccountLocked is AddAccount for a hook, which runs with the station locked.
func (st *Station) AddAccountLocked(user, password string) {
	if st.accounts == nil {
		st.accounts = map[string]string{}
	}
	st.accounts[user] = password
}

// Attempts is how many BOX requests carried the credentials of user, accepted or not.
func (st *Station) Attempts(user string) (n int) {
	st.Do(func(*Station) { n = st.attempts[user] })
	return n
}
