package jarversion

import (
	"os"
	"reflect"
	"sort"
	"testing"
)

// Tamper.class and Clean.class in testdata/ are javac --release 8 output of:
//
//	package com.acme;
//	public class Tamper { public void off() {
//	    javax.baja.sys.Sys.setAuditor(null); com.tridium.sys.Nre.auditor = null; com.tridium.sys.Nre.setSecurityAuditor(null); } }
//	public class Clean { public Object get() { return javax.baja.sys.Sys.getAuditor(); } }
func memberRefsOf(t *testing.T, file string) ([]MemberRef, error) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return MemberRefs(data)
}

func has(refs []MemberRef, r MemberRef) bool {
	for _, x := range refs {
		if x == r {
			return true
		}
	}
	return false
}

func TestMemberRefsNamesTheAuditorReferences(t *testing.T) {
	refs, err := memberRefsOf(t, "Tamper.class")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []MemberRef{
		{"javax/baja/sys/Sys", "setAuditor"},
		{"com/tridium/sys/Nre", "auditor"},
		{"com/tridium/sys/Nre", "setSecurityAuditor"},
	} {
		if !has(refs, want) {
			t.Errorf("Tamper.class: no reference %v in %v", want, refs)
		}
	}
}

func TestMemberRefsOfACleanClass(t *testing.T) {
	refs, err := memberRefsOf(t, "Clean.class")
	if err != nil {
		t.Fatal(err)
	}
	if !has(refs, MemberRef{"javax/baja/sys/Sys", "getAuditor"}) {
		t.Errorf("Clean.class: getAuditor reference missing from %v", refs)
	}
	if has(refs, MemberRef{"javax/baja/sys/Sys", "setAuditor"}) {
		t.Errorf("Clean.class: a setAuditor reference appeared in %v", refs)
	}
}

// TestMemberRefsRejectsDamage: no magic, a cut constant pool and an unknown tag are errors, never a partial list.
func TestMemberRefsRejectsDamage(t *testing.T) {
	data, err := os.ReadFile("testdata/Tamper.class")
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string][]byte{
		"empty":     nil,
		"no magic":  append([]byte{0, 0, 0, 0}, data[4:]...),
		"truncated": data[:60],
		"bad tag":   append(append([]byte{}, data[:10]...), 99),
	}
	var names []string
	for n := range bad {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if refs, err := MemberRefs(bad[n]); err == nil || refs != nil {
			t.Errorf("%s: MemberRefs = %v, %v; want nil and an error", n, refs, err)
		}
	}
}

// TestMemberRefsIsStable: the same bytes give the same list.
func TestMemberRefsIsStable(t *testing.T) {
	a, _ := memberRefsOf(t, "Tamper.class")
	b, _ := memberRefsOf(t, "Tamper.class")
	if !reflect.DeepEqual(a, b) {
		t.Error("two reads differ")
	}
}

// TestMemberRefsNeverPanics: every cut of a class and every single-byte change of its pool is a list or an
// error, never a panic (a jar we did not write may hold any bytes).
func TestMemberRefsNeverPanics(t *testing.T) {
	data, err := os.ReadFile("testdata/Tamper.class")
	if err != nil {
		t.Fatal(err)
	}
	for n := range data {
		MemberRefs(data[:n])
	}
	for i := 8; i < len(data); i++ {
		for _, b := range []byte{0, 1, 0xff} {
			mut := append([]byte{}, data...)
			mut[i] = b
			MemberRefs(mut)
		}
	}
}
