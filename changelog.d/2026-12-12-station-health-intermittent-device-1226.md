### Added — `n4_station_health` drivers with `device_detail`: the intermittent device (#1226)

- Each network entry gains `intermittent`: `[{device, fault_points, total_points}]` (`[]` when none), the devices that are neither down, in fault nor disabled and have at least one proxy point in fault. A device that answers some requests is never marked down (a good answer resets its failure counter), yet each timeout stalls the poll thread of its network; the report counted those points and that device separately and did not join them.
- A network with a `bus` or `single` pattern keeps it and still fills `intermittent`; a network with neither gets `pattern: {kind: "intermittent", devices, total, hint}`. `intermittent_note` says it is a lead from status only: the cause of a point's fault is not read.
- Built from the device and point rows the section already reads: no new request. Without `device_detail` the section is unchanged.
- Not run on a station with a flapping device (gap B1480-G1).
