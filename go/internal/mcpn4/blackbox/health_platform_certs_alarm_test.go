package blackbox

// n4_station_health platform=true: whether a certificate expiry will alarm, where each station
// certificate is used, and whether each service serves the certificate it was asked to serve (#1215).
// By default nothing alarms: the expiry point has no alarm extension until a person adds one.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const noAlarmWarning = "nothing on this station will alarm when this certificate expires"

// pfExpiry is the expiry point of the station certificate alias.
func pfExpiry(st *boxstation.Station, alias string) *boxstation.Node {
	return st.Root().Child("Services").Child("SecurityService").Child("certificates").Child(alias).Child("expiry")
}

// pfAlarmExt adds to the expiry point of alias an alarm extension of type typ with its slots:
// alarmClass and an offnormalAlgorithm holding lowLimit (an empty text leaves the slot out).
func pfAlarmExt(st *boxstation.Station, alias, typ, class, lowLimit string) {
	st.Do(func(st *boxstation.Station) {
		ext := st.Component(pfExpiry(st, alias), "ExpiryAlarmExt", typ, "")
		if class != "" {
			ext.Children = append(ext.Children, &boxstation.Node{Name: "alarmClass", Type: "baja:String", Value: class})
		}
		if lowLimit != "" {
			algo := st.Component(ext, "offnormalAlgorithm", "alarm:OutOfRangeAlgorithm", "")
			algo.Children = append(algo.Children, &boxstation.Node{Name: "lowLimit", Type: "baja:Double", Value: lowLimit})
		}
	})
}

// pfStockExpiry gives the expiry point of alias the one child a stock point has, its proxyExt.
func pfStockExpiry(st *boxstation.Station, alias string) {
	st.Do(func(st *boxstation.Station) {
		st.Component(pfExpiry(st, alias), "proxyExt", "control:NullProxyExt", "")
	})
}

// pfService adds Services/<name> with a serverCertificateHealth holding the given slots.
func pfCertService(st *boxstation.Station, name string, health ...*boxstation.Node) {
	st.Do(func(st *boxstation.Station) {
		svc := st.Component(st.Root().Child("Services"), name, "baja:Component", "")
		st.Component(svc, "serverCertificateHealth", "baja:Component", "").Children = health
	})
}

func pfSlot(name, value string) *boxstation.Node {
	return &boxstation.Node{Name: name, Type: "baja:String", Value: value}
}

func pfCert(t *testing.T, p map[string]any, alias string) map[string]any {
	t.Helper()
	for _, c := range objects(p["certificates"]) {
		if c["alias"] == alias && c["store"] == "station" {
			return c
		}
	}
	t.Fatalf("no station certificate %s in %v", alias, p["certificates"])
	return nil
}

func TestStationHealthPlatformSaysAStockCertificateWillNotAlarmWhenItExpires(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfStockExpiry(r.Station, "default")
	p := pfPlatform(t, r, Args{"platform": true})
	want := map[string]any{"present": false, "alarm_class": nil, "low_limit_days": nil}
	if got := pfCert(t, p, "default")["alarm"]; !reflect.DeepEqual(got, want) {
		t.Errorf("alarm = %v, want %v", got, want)
	}
	if !pfWarned(p, "default", "station store", noAlarmWarning) {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestStationHealthPlatformReadsTheAlarmExtensionUnderTheExpiryPoint(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfAlarmExt(r.Station, "default", "nss:ExpiryAlarmExt", "Critical", "30")
	p := pfPlatform(t, r, Args{"platform": true})
	want := map[string]any{"present": true, "alarm_class": "Critical", "low_limit_days": 30.0}
	if got := pfCert(t, p, "default")["alarm"]; !reflect.DeepEqual(got, want) {
		t.Errorf("alarm = %v, want %v", got, want)
	}
	if pfWarned(p, "default", noAlarmWarning) || !pfWarned(p, "tlsrenew", noAlarmWarning) {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestStationHealthPlatformLeavesASlotTheStationDoesNotReturnNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfAlarmExt(r.Station, "default", "nss:ExpiryAlarmExt", "", "")
	c := pfCert(t, pfPlatform(t, r, Args{"platform": true}), "default")
	alarm, _ := c["alarm"].(map[string]any)
	if alarm["present"] != true || alarm["alarm_class"] != nil || alarm["low_limit_days"] != nil {
		t.Errorf("alarm = %v", alarm)
	}
	if note, _ := c["alarm_note"].(string); !strings.Contains(note, "alarmClass") || !strings.Contains(note, "lowLimit") {
		t.Errorf("alarm_note = %q", c["alarm_note"])
	}
	if v, has := c["used_in"]; !has || v != nil {
		t.Errorf("used_in = %v (present %v)", v, has)
	}
}

func TestStationHealthPlatformGivesWhereACertificateIsUsedAsTheStationWritesIt(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	r.Station.Do(func(st *boxstation.Station) {
		info := st.Root().Child("Services").Child("SecurityService").Child("certificates").Child("default")
		info.Children = append(info.Children, pfSlot("usedIn", "station:|slot:/Services/WebService;station:|slot:/Services/FoxService"))
	})
	if got := pfCert(t, pfPlatform(t, r, Args{"platform": true}), "default")["used_in"]; got != "station:|slot:/Services/WebService;station:|slot:/Services/FoxService" {
		t.Errorf("used_in = %v", got)
	}
}

func TestStationHealthPlatformNamesTheCertificateAServiceAskedForAndTheOneItGot(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfCertService(r.Station, "FoxService", pfSlot("requested", "myalias"), pfSlot("returned", "default"), pfSlot("status", "{fault}"))
	pfCertService(r.Station, "WebService", pfSlot("requested", "default"), pfSlot("returned", "default"), pfSlot("status", "{ok}"))
	p := pfPlatform(t, r, Args{"platform": true})
	want := []any{
		map[string]any{"service": "FoxService", "requested": "myalias", "returned": "default", "status": "{fault}"},
		map[string]any{"service": "WebService", "requested": "default", "returned": "default", "status": "{ok}"},
	}
	if !reflect.DeepEqual(p["served"], want) {
		t.Errorf("served = %v", p["served"])
	}
	if !pfWarned(p, "FoxService", "myalias", "default", "instead") || pfWarned(p, "WebService", "instead") {
		t.Errorf("warnings = %v", p["warnings"])
	}
}

func TestStationHealthPlatformLeavesAServedFigureTheStationDoesNotGiveNull(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfCertService(r.Station, "FoxService", pfSlot("requested", "default"))
	p := pfPlatform(t, r, Args{"platform": true})
	want := []any{map[string]any{"service": "FoxService", "requested": "default", "returned": nil, "status": nil}}
	if !reflect.DeepEqual(p["served"], want) {
		t.Errorf("served = %v", p["served"])
	}
	if note, _ := p["served_note"].(string); !strings.Contains(note, "WebService") || !strings.Contains(note, "returned") {
		t.Errorf("served_note = %q", p["served_note"])
	}
	if pfWarned(p, "instead") {
		t.Errorf("a missing slot is not a mismatch: %v", p["warnings"])
	}
}

// An expired certificate keeps today's warning; the new warning is added beside it, not merged into it.
func TestStationHealthPlatformAddsTheNoAlarmWarningBesideTheExpiredOne(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfStationCerts(r.Station, map[string]string{"lapsed": "-73,0 {down}"})
	p := pfPlatform(t, r, Args{"platform": true})
	var expired, noAlarm string
	for _, w := range p["warnings"].([]any) {
		s := w.(string)
		if strings.Contains(s, "lapsed") && strings.Contains(s, "expired") {
			expired = s
		}
		if strings.Contains(s, "lapsed") && strings.Contains(s, noAlarmWarning) {
			noAlarm = s
		}
	}
	if expired == "" || noAlarm == "" || expired == noAlarm || strings.Contains(expired, "alarm") {
		t.Errorf("expired %q, no-alarm %q", expired, noAlarm)
	}
}

// The extra reads are slot loads under the certificates folder, the extension and the two services,
// sent only with platform=true.
func TestStationHealthPlatformReadsOnlySlotLoadsForItsCertificateFacts(t *testing.T) {
	t.Parallel()
	r, _ := pfRig(t, licRecorded(t))
	pfAlarmExt(r.Station, "default", "nss:ExpiryAlarmExt", "Critical", "30")
	pfCertService(r.Station, "FoxService", pfSlot("requested", "default"), pfSlot("returned", "default"))
	var loads []string
	r.Station.SetFaults(boxstation.Faults{Refuse: func(st *boxstation.Station, sck string, arg map[string]any) error {
		if ord, _ := arg["o"].(string); sck == "loadSlots" && (strings.Contains(ord, "SecurityService") || strings.Contains(ord, "FoxService") || strings.Contains(ord, "WebService")) {
			loads = append(loads, ord)
		}
		return nil
	}})
	r.Srv.OK("n4_station_health", Args{"cpu_samples": 0})
	if len(loads) != 0 {
		t.Errorf("a call without platform loaded %q", loads)
	}
	pfPlatform(t, r, Args{"platform": true})
	for _, l := range loads {
		if !strings.Contains(l, "/Services/SecurityService/certificates") && !strings.HasSuffix(l, "/Services/FoxService") && !strings.HasSuffix(l, "/Services/WebService") {
			t.Errorf("an unexpected load: %s", l)
		}
	}
	if len(loads) < 3 {
		t.Errorf("loads = %q", loads)
	}
}
