package secs

import (
	"strings"
	"testing"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/secs2"
)

func TestAnnotateS6F11Body(t *testing.T) {
	ann := &ChecklistAnnotations{
		CEIDNames:  map[int]string{10001: "OnlineRemote"},
		RPTIDNames: map[int]string{30001: "Report_ControlState"},
		RPTIDLinks: map[int][]string{
			30001: {"Clock", "ControlState"},
		},
		ValueMaps: map[string]map[string]string{
			"ControlState": {"5": "On-line/Remote", "1": "Off-line/Equipment Off-line"},
		},
	}

	dataid := secs2.NewUintItem(2, 0)
	ceid := secs2.NewUintItem(4, 10001)
	rptid := secs2.NewUintItem(2, 30001)
	clock := secs2.NewASCIIItem("2025021309391254")
	ctrlState := secs2.NewUintItem(1, 5)

	vars := secs2.NewListItem(clock, ctrlState)
	report := secs2.NewListItem(rptid, vars)
	reports := secs2.NewListItem(report)
	root := secs2.NewListItem(dataid, ceid, reports)

	result := ann.AnnotateS6F11Body(root)

	if !strings.Contains(result, "// OnlineRemote") {
		t.Errorf("missing CEID annotation, got:\n%s", result)
	}
	if !strings.Contains(result, "// Report_ControlState") {
		t.Errorf("missing RPTID annotation, got:\n%s", result)
	}
	if !strings.Contains(result, "// Clock") {
		t.Errorf("missing VID Clock annotation, got:\n%s", result)
	}
	if !strings.Contains(result, "// ControlState  5-On-line/Remote") {
		t.Errorf("missing VID ControlState with ValueMap, got:\n%s", result)
	}
}

func TestAnnotateS6F11BodyNestedVIDKeepsIndentation(t *testing.T) {
	ann := &ChecklistAnnotations{
		RPTIDNames: map[int]string{8703: "Report_SlotMap"},
		RPTIDLinks: map[int][]string{
			8703: {"SlotMap"},
		},
	}

	dataid := secs2.NewUintItem(2, 316)
	ceid := secs2.NewUintItem(4, 20033)
	rptid := secs2.NewUintItem(2, 8703)
	slotMap := secs2.NewListItem(
		secs2.NewUintItem(1, 3),
		secs2.NewUintItem(1, 1),
	)

	vars := secs2.NewListItem(slotMap)
	report := secs2.NewListItem(rptid, vars)
	reports := secs2.NewListItem(report)
	root := secs2.NewListItem(dataid, ceid, reports)

	result := ann.AnnotateS6F11Body(root)

	if !strings.Contains(result, "\t\t\t\t<L [2]\n\t\t\t\t  <U1 [1] 3>\n\t\t\t\t  <U1 [1] 1>\n\t\t\t\t>  // SlotMap") {
		t.Errorf("nested VID should keep outer indentation on every line, got:\n%s", result)
	}
}

func TestAnnotateS6F11BodyNil(t *testing.T) {
	var ann *ChecklistAnnotations = nil
	dataid := secs2.NewUintItem(2, 0)
	ceid := secs2.NewUintItem(4, 10001)
	root := secs2.NewListItem(dataid, ceid)
	result := ann.AnnotateS6F11Body(root)
	if !strings.Contains(result, "10001") {
		t.Errorf("nil annotations should still produce SML, got:\n%s", result)
	}
}

func TestItemToInt(t *testing.T) {
	val := secs2.NewUintItem(4, 10001)
	got := itemToInt(val)
	if got != 10001 {
		t.Errorf("expected 10001, got %d", got)
	}
}

func TestFormatS5F1Alarm(t *testing.T) {
	item := secs2.L(
		secs2.B(0x81),
		secs2.U4(1032),
		secs2.A("[ERROR]E87CarrierAbsent"),
	)
	msg, err := hsms.NewDataMessage(5, 1, true, 1, hsms.ToSystemBytes(12345), item)
	if err != nil {
		t.Fatalf("new data message: %v", err)
	}

	logger := NewTraceLogger(1, "Test")
	alarm := logger.formatS5F1Alarm(&TraceInfo{
		Raw:      hsms.MsgHexString(msg.ToBytes()),
		ID:       "12345",
		MsgType:  "data.msg",
		Stream:   "5",
		Function: "1",
	})

	for _, want := range []string{
		"[SB:12345]",
		"S5F1 Equipment Alarm",
		"ALCD=0x81",
		"ALID=1032",
		"ALTX=[ERROR]E87CarrierAbsent",
	} {
		if !strings.Contains(alarm, want) {
			t.Fatalf("alarm missing %q, got %q", want, alarm)
		}
	}
}
