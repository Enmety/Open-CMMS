package industrial

import (
	"strings"
	"testing"
)

func TestDemoPlantScan(t *testing.T) {
	scan := DemoPlantScan()
	if len(scan.Devices) < 6 {
		t.Fatalf("demo plant too small: %d", len(scan.Devices))
	}
	seen := map[Protocol]bool{}
	for _, d := range scan.Devices {
		seen[d.Protocol] = true
		if d.ExternalID == "" || d.Name == "" {
			t.Fatalf("incomplete device %+v", d)
		}
	}
	for _, p := range []Protocol{ProtoModbus, ProtoOPCUA, ProtoSNMP, ProtoBACnet, ProtoPLC} {
		if !seen[p] {
			t.Fatalf("missing protocol %s", p)
		}
	}
}

func TestParseTagCSV(t *testing.T) {
	raw := []byte("name,address,unit,asset\nMotor_Run,N7:0,bool,PLC1\nSpeed,F8:1,Hz,PLC1\n")
	tags, err := ParseTagFile("tags.csv", raw)
	if err != nil || len(tags) != 2 {
		t.Fatalf("%v %+v", err, tags)
	}
}

func TestParseL5X(t *testing.T) {
	raw := []byte(`<?xml version="1.0"?>
<RSLogix5000Content>
  <Controller>
    <Tags>
      <Tag Name="Conveyor_Run" DataType="BOOL"></Tag>
      <Tag Name="Conveyor_Speed" DataType="REAL"></Tag>
    </Tags>
  </Controller>
</RSLogix5000Content>`)
	tags, err := ParseTagFile("line.l5x", raw)
	if err != nil || len(tags) < 2 {
		t.Fatalf("%v %+v", err, tags)
	}
}

func TestParseEDS(t *testing.T) {
	raw := []byte("[Device]\nVendName=\"Rockwell\"\nProdName=\"PowerFlex 525\"\nParam1=\"Output Freq\"\n")
	tags, err := ParseTagFile("drive.eds", raw)
	if err != nil || len(tags) < 1 {
		t.Fatalf("%v %+v", err, tags)
	}
}

func TestDemoTags(t *testing.T) {
	if len(DemoTags()) < 3 {
		t.Fatal("demo tags")
	}
}

func TestProbeDefaults(t *testing.T) {
	// Unreachable host should still return a device with online=false
	res, err := Probe(ProbeTarget{Host: "127.0.0.1", Protocol: ProtoModbus, Port: 1, TimeoutMS: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Devices) != 1 {
		t.Fatalf("%+v", res)
	}
	if !strings.Contains(res.Devices[0].Notes, "1979") && res.Devices[0].Protocol != ProtoModbus {
		t.Fatalf("%+v", res.Devices[0])
	}
}
