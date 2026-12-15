### Changed — dashboard-login template: one first screen for every user name, https for a forced change

- The password page is chosen from the station's configured schemes (`SchemeChoice`), not from a lookup of the
  requested user: an unknown name and a known non-digest user get the same screen. Every scheme digest: the custom
  page; any other scheme (LDAP, single sign-on, two-factor) or an unreadable list: Niagara's own page. Two-factor
  accounts use the stock login. The "accepted limitation" note in the README and `types/dashboard.md` is replaced.
- Asset paths are normalised before lookup: `..`, a backslash, `%` or a leading `//` map to a file that does not exist
  on both the module's own branch and the fallback.
- A hit on the login page without a web session no longer creates one: the dashboard target goes in the
  `niagara_origin_uri` cookie that Niagara's redirect already reads.
- A forced password change on a request that is not secure shows a notice instead of the form, and `login.js` refuses
  to submit it unless the page was loaded over `https:`.
- `types/dashboard.md` records that Niagara's login forms and `/j_security_check` carry no request token.
- `tests/dashboard-login-template.bats` runs every pure test of the template and the `login.js` https gate.
