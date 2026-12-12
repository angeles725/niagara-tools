### Fixed — `n4_rollback` of a created role no longer refuses over `hierarchy_RoleHierarchies`

- Rolling back a batch that created a `baja:Role` was always refused on a station with the hierarchy module, because the station adds a `hierarchy_RoleHierarchies` child (type `hierarchy:RoleHierarchies`) to every role the moment it exists, and the rollback counted it as work its create did not make. That one station-managed child type is now ignored; any other child or link the create did not make still refuses the rollback as before (seen live on a 4.15.6.20 station, 2026-12-11).
