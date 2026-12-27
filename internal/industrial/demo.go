package industrial

// DemoPlantScan returns a realistic legacy+modern facility fixture:
// Allen-Bradley PLC, Modbus VFD, BACnet AHU, SNMP UPS — for 1-click import testing.
func DemoPlantScan() ScanResult {
	return ScanResult{
		Source: "demo_plant",
		Target: "Demo Plant (Simulated Legacy + Modern Facility)",
		Devices: []Device{
			{
				ExternalID: "plant-plc-clx-01", Protocol: ProtoPLC, Name: "Allen-Bradley ControlLogix PLC",
				Kind: "equipment", IP: "10.20.1.10", Port: 44818, Model: "1756-L82E", Vendor: "Rockwell Automation",
				Serial: "AB-CLX-88210", Building: "Production Hall", Room: "Controls Cabinet A",
				Online: true, System: "Controls", Subsystem: "PLC", EquipmentClass: "PLC",
				Notes: "CompactLogix/ControlLogix chassis — L5X tag import supported",
				MeterName: "PLC Scan Cycle", MeterUnit: "ms",
			},
			{
				ExternalID: "plant-vfd-modbus-01", Protocol: ProtoModbus, Name: "Modbus TCP VFD — Conveyor Drive",
				Kind: "equipment", IP: "10.20.1.21", Port: 502, Model: "PowerFlex 525", Vendor: "Allen-Bradley",
				Serial: "PF525-1021", Building: "Production Hall", Room: "Line 1",
				Online: true, System: "Drives", Subsystem: "Conveyor", EquipmentClass: "VFD",
				Notes: "Modbus TCP port 502 — industrial standard since 1979",
				MeterName: "Output Frequency", MeterUnit: "Hz",
			},
			{
				ExternalID: "plant-vfd-modbus-02", Protocol: ProtoModbus, Name: "Modbus TCP VFD — Pump P-101",
				Kind: "equipment", IP: "10.20.1.22", Port: 502, Model: "PowerFlex 755", Vendor: "Allen-Bradley",
				Serial: "PF755-1022", Building: "Utility Building", Room: "Pump Room",
				Online: true, System: "Drives", Subsystem: "Pumps", EquipmentClass: "VFD",
				Notes: "Process water pump VFD via Modbus TCP",
				MeterName: "Motor Current", MeterUnit: "A",
			},
			{
				ExternalID: "plant-opcua-01", Protocol: ProtoOPCUA, Name: "OPC-UA Gateway — SCADA Bridge",
				Kind: "equipment", IP: "10.20.1.30", Port: 4840, Model: "OPC-UA Server", Vendor: "Plant SCADA",
				Serial: "OPCUA-1030", Building: "Production Hall", Room: "Controls Cabinet A",
				Online: true, System: "Controls", Subsystem: "SCADA", EquipmentClass: "Gateway",
				Notes: "OPC-UA port 4840 endpoint for historian & HMI",
			},
			{
				ExternalID: "plant-bacnet-ahu-01", Protocol: ProtoBACnet, Name: "BACnet/IP AHU-1 Air Handler",
				Kind: "equipment", IP: "10.20.2.40", Port: 47808, Model: "BACnet AHU Controller", Vendor: "Building Automation",
				Serial: "BAC-AHU-01", Building: "Utility Building", Room: "Mechanical Penthouse",
				Online: true, System: "HVAC", Subsystem: "Air Handling", EquipmentClass: "AHU",
				Notes: "BACnet/IP UDP 47808 — HVAC Who-Is discovery",
				MeterName: "Supply Air Temp", MeterUnit: "°F",
			},
			{
				ExternalID: "plant-bacnet-ahu-02", Protocol: ProtoBACnet, Name: "BACnet/IP AHU-2 Air Handler",
				Kind: "equipment", IP: "10.20.2.41", Port: 47808, Model: "BACnet AHU Controller", Vendor: "Building Automation",
				Serial: "BAC-AHU-02", Building: "Production Hall", Room: "Roof Mech",
				Online: true, System: "HVAC", Subsystem: "Air Handling", EquipmentClass: "AHU",
				Notes: "Secondary AHU serving production floor",
				MeterName: "Filter DP", MeterUnit: "inWC",
			},
			{
				ExternalID: "plant-snmp-ups-01", Protocol: ProtoSNMP, Name: "SNMP UPS — MDF Rack A",
				Kind: "it", IP: "10.20.3.50", Port: 161, Model: "Smart-UPS 3000", Vendor: "APC",
				Serial: "UPS-SNMP-50", Building: "Utility Building", Room: "MDF",
				Online: true, System: "Power", Subsystem: "UPS", EquipmentClass: "UPS",
				Notes: "SNMP v1/v2c UDP 161 — sysDescr/sysName since 1988",
				MeterName: "Battery Charge", MeterUnit: "%",
			},
			{
				ExternalID: "plant-snmp-switch-01", Protocol: ProtoSNMP, Name: "SNMP Managed Switch — Plant Core",
				Kind: "it", IP: "10.20.3.51", Port: 161, Model: "Catalyst Industrial", Vendor: "Cisco",
				Serial: "SW-SNMP-51", Building: "Utility Building", Room: "MDF",
				Online: true, System: "Network", Subsystem: "Switching", EquipmentClass: "Switch",
				Notes: "Legacy SNMP-managed industrial Ethernet switch",
			},
		},
	}
}
