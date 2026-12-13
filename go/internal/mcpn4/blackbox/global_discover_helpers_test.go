package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// A station with one network of each driver the issue names (BACnet, Modbus TCP, Niagara, SNMP, oBIX),
// LonWorks and NRIO (discovery that changes the network) and one driver outside the list (KNX). The
// slot names and BQL columns are from the 4.14.0.162 sources, not captures of a station.
const (
	gdNetworksCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/BacnetNetwork,BacnetNetwork,bacnet:BacnetNetwork,0,true\n" +
		"slot:/Drivers/ModbusTcpNetwork,ModbusTcpNetwork,modbusTcp:ModbusTcpNetwork,0,true\n" +
		"slot:/Drivers/NiagaraNetwork,NiagaraNetwork,niagaraDriver:NiagaraNetwork,0,true\n" +
		"slot:/Drivers/SnmpNetwork,SnmpNetwork,snmp:SnmpNetwork,0,true\n" +
		"slot:/Drivers/ObixNetwork,ObixNetwork,obixDriver:ObixNetwork,0,true\n" +
		"slot:/Drivers/LonNetwork,LonNetwork,lonworks:LonNetwork,0,true\n" +
		"slot:/Drivers/NrioNetwork,NrioNetwork,nrio:NrioNetwork,1,false\n" +
		"slot:/Drivers/KnxNetwork,KnxNetwork,knx:KnxNetwork,0,true\n"
	gdDevicesCSV = "Slot Path,Name,Type,Bits,Enabled\n" +
		"slot:/Drivers/BacnetNetwork/localDevice,localDevice,bacnet:LocalBacnetDevice,0,true\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1,Ahu1,bacnet:BacnetDevice,0,true\n" +
		"slot:/Drivers/ModbusTcpNetwork/Meter,Meter,modbusTcp:ModbusTcpDevice,4,true\n" +
		"slot:/Drivers/NiagaraNetwork/Sup,Sup,niagaraDriver:NiagaraStation,0,true\n" +
		"slot:/Drivers/SnmpNetwork/Switch,Switch,snmp:SnmpDevice,0,true\n" +
		"slot:/Drivers/ObixNetwork/Hub,Hub,obixDriver:ObixClient,0,true\n" +
		"slot:/Drivers/KnxNetwork/K1,K1,knx:KnxDevice,0,true\n"
	gdPointsCSV = "Slot Path,Name,Type,Bits,Type\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/T1,T1,control:NumericPoint,0,bacnet:BacnetNumericProxyExt\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/T2,T2,control:NumericPoint,16,bacnet:BacnetNumericProxyExt\n" +
		"slot:/Drivers/BacnetNetwork/Ahu1/points/T3,T3,control:NumericPoint,20,bacnet:BacnetNumericProxyExt\n" +
		"slot:/Drivers/ModbusTcpNetwork/Meter/points/kW,kW,control:NumericPoint,2,modbusTcp:ModbusTcpProxyExt\n"
	gdDetailCSV = "Slot Path,Type,FaultCause,LastOk,LastFail,LastFailCause,DeviceAddress,Address\n" +
		"slot:/Drivers/ModbusTcpNetwork/Meter,modbusTcp:ModbusTcpDevice,,2026-12-13 10:00,2026-12-13 10:05,timeout,,NULL\n"
)

// gdAddressRoutes answers each address query of the tool: the needle is the query it sends.
var gdAddressRoutes = map[string]string{
	"select slotPath, address from bacnet:BacnetDevice":                      "Slot Path,Address\nslot:/Drivers/BacnetNetwork/Ahu1,2:0c\n",
	"select slotPath, config.deviceObject.objectId from bacnet:BacnetDevice": "Slot Path,ObjectId\nslot:/Drivers/BacnetNetwork/Ahu1,device:2012\n",
	"select slotPath, deviceAddress from modbusTcp:ModbusTcpDevice":          "Slot Path,DeviceAddress\nslot:/Drivers/ModbusTcpNetwork/Meter,7\n",
	"select slotPath, ipAddress from modbusTcp:ModbusTcpDevice":              "Slot Path,IpAddress\nslot:/Drivers/ModbusTcpNetwork/Meter,10.0.0.7\n",
	"select slotPath, port from modbusTcp:ModbusTcpDevice":                   "Slot Path,Port\nslot:/Drivers/ModbusTcpNetwork/Meter,502\n",
	"select slotPath, address from niagaraDriver:NiagaraStation":             "Slot Path,Address\nslot:/Drivers/NiagaraNetwork/Sup,ip:10.0.0.9\n",
	"select slotPath, hostModel from niagaraDriver:NiagaraStation":           "Slot Path,HostModel\nslot:/Drivers/NiagaraNetwork/Sup,Jace8000\n",
	"select slotPath, version from niagaraDriver:NiagaraStation":             "Slot Path,Version\nslot:/Drivers/NiagaraNetwork/Sup,4.14.0.162\n",
	"select slotPath, ipAddress from snmp:SnmpDevice":                        "Slot Path,IpAddress\nslot:/Drivers/SnmpNetwork/Switch,10.0.0.20\n",
	"select slotPath, port from snmp:SnmpDevice":                             "Slot Path,Port\nslot:/Drivers/SnmpNetwork/Switch,161\n",
	"select slotPath, lobby from obixDriver:ObixClient":                      "Slot Path,Lobby\nslot:/Drivers/ObixNetwork/Hub,http://10.0.0.30/obix\n",
}

// gdRig is a connected servlet rig that answers the inventory queries; the address queries named in
// drop get no answer (a 404), as a station that cannot resolve the column would.
func gdRig(t *testing.T, drop ...string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	routes := []boxstation.OrdRoute{
		{Needle: "from driver:DeviceNetwork", Body: []byte(gdNetworksCSV)},
		{Needle: "select slotPath, type, faultCause", Body: []byte(gdDetailCSV)},
		{Needle: "from driver:Device", Body: []byte(gdDevicesCSV)},
		{Needle: "from control:ControlPoint", Body: []byte(gdPointsCSV)},
	}
next:
	for needle, body := range gdAddressRoutes {
		for _, d := range drop {
			if strings.Contains(needle, d) {
				continue next
			}
		}
		routes = append([]boxstation.OrdRoute{{Needle: needle, Body: []byte(body)}}, routes...)
	}
	routeOrds(sv, routes...)
	return r, sv
}

func gdByName(t *testing.T, list any, key, name string) map[string]any {
	t.Helper()
	items, ok := list.([]map[string]any)
	if !ok {
		items = objects(list)
	}
	for _, m := range items {
		if m[key] == name {
			return m
		}
	}
	t.Fatalf("no entry with %s %q in %v", key, name, list)
	return nil
}
