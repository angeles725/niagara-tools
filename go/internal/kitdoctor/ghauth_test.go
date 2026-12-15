package kitdoctor

import "testing"

func TestGhAuthUsesOnlyTheExitCodeAndNeverCapturesOutput(t *testing.T) {
	secret := "Logged in as someone (token: ghp_CANARY)"
	cases := []struct {
		res  Result
		want Status
		sub  string
	}{
		{Result{Out: secret}, Pass, "authenticated"},
		{Result{Exit: 1, Out: secret}, Warn, "not authenticated"},
		{Result{Exit: -1, Err: errNotFound}, Warn, "gh not found"},
	}
	for _, c := range cases {
		f := &fake{res: map[string]Result{"gh": c.res}}
		r := checkGh(hostWith(f))
		if r.Status != c.want || !has(r.Detail, c.sub) {
			t.Errorf("row = %+v, want %s naming %q", r, c.want, c.sub)
		}
		if has(r.Detail+r.Fix, "CANARY") {
			t.Errorf("row shows gh output: %+v", r)
		}
		if c.want != Pass && !has(r.Fix, "gh auth login") && c.res.Err == nil {
			t.Errorf("fix = %q", r.Fix)
		}
		call, ok := f.callOf("gh")
		if !ok || call.capture || !has(joined(call.argv), "gh auth status") {
			t.Errorf("call = %+v, want `gh auth status` with output discarded", call)
		}
	}
}
