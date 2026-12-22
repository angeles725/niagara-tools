package blackbox

// A created component the station itself gave a child (the hierarchy service adds
// hierarchy_RoleHierarchies to every baja:Role on 4.15, seen live 2026-12-11) still rolls back;
// any other child its create did not make still refuses it.

import (
	"slices"
	"testing"
)

func TestRollbackOfACreateIgnoresTheStationManagedRoleHierarchies(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	out, _ := d.createFolder("Box")
	d.Add(d.node("Box").Handle, "hierarchy_RoleHierarchies", "hierarchy:RoleHierarchies")
	back := d.rollback(out["batch_id"])
	if back["verdict"] != "verified" || slices.Contains(d.children(), "Box") {
		t.Errorf("back = %v, children %v", back, d.children())
	}
}

func TestRollbackOfACreateStillRefusesAnotherTypeUnderTheRoleHierarchiesName(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	out, box := d.createFolder("Box")
	d.Add(d.node("Box").Handle, "hierarchy_RoleHierarchies", "baja:Folder")
	text := d.refusedRollback(out["batch_id"])
	wantAll(t, text, box, "holds child(ren) or link(s) its create did not make: hierarchy_RoleHierarchies")
}
