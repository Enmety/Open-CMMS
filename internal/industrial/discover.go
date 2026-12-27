// Package industrial provides Industrial & Legacy Discovery (Modbus TCP, OPC-UA,
// SNMP, BACnet/IP) plus PLC tag import and Demo Plant Scan for Open-CMMS.
// All code in this package is original MIT-licensed work.
package industrial

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// Protocol identifies an industrial / building discovery method.
type Protocol string

const (
	ProtoModbus Protocol = "modbus_tcp"
	ProtoOPCUA  Protocol = "opcua"
	ProtoSNMP   Protocol = "snmp"
	ProtoBACnet Protocol = "bacnet"
	ProtoPLC    Protocol = "plc_tags"
)

// Device is a discovered industrial / legacy asset candidate.
type Device struct {
	ExternalID string   `json:"external_id"`
	Protocol   Protocol `json:"protocol"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	IP         string   `json:"ip"`
	Port       int      `json:"port"`
	Model      string   `json:"model,omitempty"`
	Vendor     string   `json:"vendor,omitempty"`
	Serial     string   `json:"serial,omitempty"`
	Location   string   `json:"location,omitempty"`
	Building   string   `json:"building,omitempty"`
	Room       string   `json:"room,omitempty"`
	Online     bool     `json:"online"`
	Notes      string   `json:"notes,omitempty"`
	// ISO 14224-ish
	System         string `json:"system,omitempty"`
	Subsystem      string `json:"subsystem,omitempty"`
	EquipmentClass string `json:"equipment_class,omitempty"`
	// Meter hints
	MeterName string `json:"meter_name,omitempty"`
	MeterUnit string `json:"meter_unit,omitempty"`
}

// ScanResult is returned by live probes and Demo Plant Scan.
type ScanResult struct {
	Source  string   `json:"source"`
	Target  string   `json:"target,omitempty"`
	Devices []Device `json:"devices"`
	Warnings []string `json:"warnings,omitempty"`
}

// ProbeTarget describes a host/protocol probe request.
type ProbeTarget struct {
	Host     string   `json:"host"`
	Protocol Protocol `json:"protocol"`
	Port     int      `json:"port,omitempty"`
	Community string  `json:"community,omitempty"` // SNMP
	TimeoutMS int     `json:"timeout_ms,omitempty"`
}

// Probe runs a lightweight reachability / banner probe for industrial protocols.
// Full protocol stacks are intentionally thin for offline/self-hosted portability;
// DemoPlantScan provides rich fixtures without live plant gear.
func Probe(t ProbeTarget) (ScanResult, error) {
	host := strings.TrimSpace(t.Host)
	if host == "" {
		return ScanResult{}, fmt.Errorf("host required")
	}
	timeout := time.Duration(t.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	port := t.Port
	proto := t.Protocol
	if port == 0 {
		port = defaultPort(proto)
	}
	result := ScanResult{Source: "probe", Target: fmt.Sprintf("%s:%d", host, port), Devices: []Device{}}

	switch proto {
	case ProtoSNMP, ProtoBACnet:
		online := probeUDP(host, port, timeout)
		dev := Device{
			ExternalID: fmt.Sprintf("%s-%s-%d", proto, host, port),
			Protocol: proto, Name: fmt.Sprintf("%s @ %s", strings.ToUpper(string(proto)), host),
			Kind: "equipment", IP: host, Port: port, Online: online,
			Notes: snmpOrBacnetNotes(proto),
		}
		if proto == ProtoSNMP {
			dev.Model = "SNMP agent (sysDescr/sysName probe)"
			dev.System = "Power/Network"
			dev.EquipmentClass = "UPS/Network"
		} else {
			dev.Model = "BACnet/IP device (Who-Is)"
			dev.System = "HVAC"
			dev.EquipmentClass = "AHU/Controller"
		}
		result.Devices = append(result.Devices, dev)
		if !online {
			result.Warnings = append(result.Warnings, "UDP probe timed out — device may be filtered or offline")
		}
	default:
		online := probeTCP(host, port, timeout)
		dev := Device{
			ExternalID: fmt.Sprintf("%s-%s-%d", proto, host, port),
			Protocol: proto, Name: fmt.Sprintf("%s @ %s", label(proto), host),
			Kind: "equipment", IP: host, Port: port, Online: online,
		}
		switch proto {
		case ProtoModbus:
			dev.Model = "Modbus TCP endpoint"
			dev.Vendor = "Generic"
			dev.System = "Drives"
			dev.EquipmentClass = "VFD"
			dev.Notes = "Modbus TCP port 502 — industrial standard since 1979"
			dev.MeterName = "Modbus Register Import"
			dev.MeterUnit = "raw"
		case ProtoOPCUA:
			dev.Model = "OPC-UA endpoint"
			dev.System = "Controls"
			dev.EquipmentClass = "PLC/SCADA"
			dev.Notes = "OPC-UA port 4840 endpoint probe"
			dev.Port = port
		default:
			dev.Notes = "Industrial probe"
		}
		result.Devices = append(result.Devices, dev)
		if !online {
			result.Warnings = append(result.Warnings, "TCP connect failed — endpoint unreachable from this host")
		}
	}
	return result, nil
}

func defaultPort(p Protocol) int {
	switch p {
	case ProtoModbus:
		return 502
	case ProtoOPCUA:
		return 4840
	case ProtoSNMP:
		return 161
	case ProtoBACnet:
		return 47808
	default:
		return 0
	}
}

func label(p Protocol) string {
	switch p {
	case ProtoModbus:
		return "Modbus TCP"
	case ProtoOPCUA:
		return "OPC-UA"
	case ProtoSNMP:
		return "SNMP"
	case ProtoBACnet:
		return "BACnet/IP"
	default:
		return string(p)
	}
}

func snmpOrBacnetNotes(p Protocol) string {
	if p == ProtoSNMP {
		return "SNMP v1/v2c UDP 161 — legacy network/UPS/building equipment since 1988 (sysDescr/sysName)"
	}
	return "BACnet/IP UDP 47808 — HVAC & building automation Who-Is discovery"
}

func probeTCP(host string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, fmt.Sprintf("%d", port)), timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func probeUDP(host string, port int, timeout time.Duration) bool {
	addr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(host, fmt.Sprintf("%d", port)))
	if err != nil {
		return false
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	_, _ = conn.Write([]byte{0x30, 0x00}) // minimal datagram; reachability best-effort
	buf := make([]byte, 64)
	_, err = conn.Read(buf)
	return err == nil
}
