package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// What a station certificate says about its own expiry and use (#1215). The expiry point is created with no
// alarm extension (nss BCertificateInfo.java:63), so by default nothing alarms when a certificate expires:
// the palette offers ExpiryAlarmExt (off-normal under 30 days, fault under 0; nss module.palette:12-36), and
// the vendor guide makes it a manual step with the 30 days fixed (StationSecurity/SettingUpAlarmingFor
// CertificateExpi). Read from the loads the certificates already need: the alarm extension is the child
// of the expiry point whose type ends in AlarmExt (one more load of it for its alarmClass and the lowLimit of
// its offnormalAlgorithm), and usedIn is the CertificateInfo slot the station writes the ORDs of the services
// that use it in, kept as the station writes it. A slot the station does not return is null with a note. The
// slot names beyond the extension's type were not run on a station (the README says so).

const (
	alarmExtSuffix = "AlarmExt"
	alarmClassSlot = "alarmClass"
	alarmLimitSlot = "offnormalAlgorithm/lowLimit"
	usedInSlot     = "usedIn"
	noAlarmWarning = "certificate %s (station store): nothing on this station will alarm when this certificate expires"
	alarmExtUnread = "the alarm extension %s could not be read (%s): alarm_class and low_limit_days are null"
	alarmSlotsNone = "the station did not return %s of the alarm extension"
	usedInNone     = "the station did not return usedIn"
)

// certFacts are the alarm and use of one station certificate; noAlarm is true when the expiry point has
// no alarm extension.
type certFacts struct {
	alarm     any
	alarmNote string
	usedIn    any
	noAlarm   bool
}

// stationCertFacts reads the facts of certificate name from the load of the certificates folder
// (the children of its expiry point are in it); err is only an error that fails the whole call.
func (t *Tools) stationCertFacts(name string, nodes *pyjson.Object) (certFacts, error) {
	var f certFacts
	f.usedIn = textOrNull(nodeText(nodes, name+"/"+usedInSlot))
	kids := box.Children(nodes, name+"/"+stationExpirySlot)
	ext := ""
	for _, k := range kids.Keys() {
		if _, typ, _ := strings.Cut(pyjson.Str(lookup(box.Node(kids, k), "t")), ":"); strings.HasSuffix(typ, alarmExtSuffix) {
			ext = k
			break
		}
	}
	if ext == "" {
		f.alarm, f.noAlarm = obj("present", false, "alarm_class", nil, "low_limit_days", nil), true
		return f, nil
	}
	class, limit := any(nil), any(nil)
	loaded, _, err := t.timedLoad(stationCertsOrd+"/"+name+"/"+stationExpirySlot+"/"+ext, 2)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return f, fatal
		}
		f.alarmNote = fmt.Sprintf(alarmExtUnread, ext, lookup(section, "error"))
	} else {
		class = textOrNull(nodeText(loaded, alarmClassSlot))
		limit = daysOrNull(nodeText(loaded, alarmLimitSlot))
		var missing []string
		for _, m := range []struct {
			name string
			v    any
		}{{alarmClassSlot, class}, {alarmLimitSlot, limit}} {
			if m.v == nil {
				missing = append(missing, strings.ReplaceAll(m.name, "offnormalAlgorithm/", ""))
			}
		}
		if len(missing) > 0 {
			f.alarmNote = fmt.Sprintf(alarmSlotsNone, strings.Join(missing, " and "))
		}
	}
	f.alarm = obj("present", true, "alarm_class", class, "low_limit_days", limit)
	return f, nil
}

// nodeText is the value of the node at path as text, "" when the load has no such node.
func nodeText(nodes *pyjson.Object, path string) string {
	if n := box.Node(nodes, path); n != nil {
		return pointText(n)
	}
	return ""
}

// daysOrNull is a day figure ("30", "30.0") as a number, null for any other text.
func daysOrNull(text string) any {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return nil
	}
	return numOut(v)
}

// certEntry is one certificate as the reply lists it.
func certEntry(c platformCert) any {
	entry := obj("alias", c.alias, "store", c.store, "issued_by", c.issuer, "expires", nil, "days_left", nil)
	if c.store == stationStore {
		entry = obj("alias", c.alias, "store", c.store, "expires", nil, "days_left", nil, "status", c.status,
			"alarm", c.facts.alarm)
		if c.facts.alarmNote != "" {
			entry.Set("alarm_note", c.facts.alarmNote)
		}
		entry.Set("used_in", c.facts.usedIn)
		if c.facts.usedIn == nil {
			entry.Set("used_in_note", usedInNone)
		}
	}
	if c.expires != "" {
		entry.Set("expires", c.expires)
	}
	if c.known {
		entry.Set("days_left", c.days)
	}
	return entry
}

// certAlarmWarnings are the station certificates whose expiry nothing on the station alarms on, in their
// order; they stand beside the expiry warnings and are not merged into them.
func certAlarmWarnings(certs []platformCert) []string {
	var out []string
	for _, c := range certs {
		if c.store == stationStore && c.facts.noAlarm {
			out = append(out, fmt.Sprintf(noAlarmWarning, c.alias))
		}
	}
	return out
}
