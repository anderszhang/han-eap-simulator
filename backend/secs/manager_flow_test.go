package secs

import (
	"testing"

	"hh_eap_simualator/models"
)

func TestPrepareNextReceiveRegistersEdgeTarget(t *testing.T) {
	m := &Manager{
		connections: map[int]*EngineConnection{
			1: {
				ID:     1,
				Status: StatusConnected,
			},
		},
	}
	exec := &flowExec{
		engineID: 1,
		steps: []models.FlowStep{
			{Type: "send", Name: "Enable Event"},
			{Type: "receive", Name: "Enable Event Reply", Config: `{"matchSxFy":"S2F38","timeout":30}`},
		},
		curIdx:   0,
		edgeNext: map[int]int{0: 1},
	}

	pending := exec.prepareNextReceive(m)
	if pending == nil {
		t.Fatal("prepareNextReceive returned nil")
	}
	if pending.stepIdx != 1 {
		t.Fatalf("pending stepIdx = %d, want 1", pending.stepIdx)
	}
	if pending.matchSxFy != "S2F38" {
		t.Fatalf("pending matchSxFy = %q, want S2F38", pending.matchSxFy)
	}

	m.mu.RLock()
	handlers := m.connections[1].tempHandlers
	m.mu.RUnlock()
	if len(handlers) != 1 {
		t.Fatalf("registered handlers = %d, want 1", len(handlers))
	}
	if handlers[0].MatchSxFy != "S2F38" {
		t.Fatalf("handler MatchSxFy = %q, want S2F38", handlers[0].MatchSxFy)
	}
}

func TestNextIdxByRulesRequiresMatchOrDefault(t *testing.T) {
	exec := &flowExec{
		curIdx: 2,
		vars:   map[string]string{},
	}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if matched {
		t.Fatalf("matched = true, want false with nextIdx %d ignored", nextIdx)
	}
}

func TestNextIdxByRulesUsesDefaultWhenNoRuleMatches(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy:      "S2F36",
		DefaultStepIdx: 6,
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true for default target")
	}
	if nextIdx != 6 {
		t.Fatalf("nextIdx = %d, want default 6", nextIdx)
	}
}

func TestNextIdxByRulesMatchesEquals(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "4"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}
	if nextIdx != 5 {
		t.Fatalf("nextIdx = %d, want 5", nextIdx)
	}
}

func TestNextIdxByRulesMatchesNotEquals(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "not_equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}
	if nextIdx != 5 {
		t.Fatalf("nextIdx = %d, want 5", nextIdx)
	}
}

func TestNextIdxByRulesNotEqualsUsesNumericComparison(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "not_equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0x04"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if matched {
		t.Fatalf("matched = true, want false with nextIdx %d ignored", nextIdx)
	}
}

func TestNextIdxByRulesMatchesHexAckAsDecimal(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0x04"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true for 0x04 == 4")
	}
	if nextIdx != 5 {
		t.Fatalf("nextIdx = %d, want 5", nextIdx)
	}
}

func TestNextIdxByRulesMatchesBinaryAckAsDecimal(t *testing.T) {
	exec := &flowExec{vars: map[string]string{}}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 5},
		},
	}

	nextIdx, matched, err := exec.nextIdxByRules(cfg, map[string]string{"ack": "0b100"}, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true for 0b100 == 4")
	}
	if nextIdx != 5 {
		t.Fatalf("nextIdx = %d, want 5", nextIdx)
	}
}

func TestExtractSMLValueReturnsBinaryAck(t *testing.T) {
	got := extractSMLValue("S2F36\n<B [1] 0x00>\n.", "")
	if got != "0b0" {
		t.Fatalf("extractSMLValue = %q, want 0b0", got)
	}
}

func TestReceiveRuleMatchesRootAckVariable(t *testing.T) {
	exec := &flowExec{
		lastRecv: "S2F38\n<B [1] 0x00>\n.",
		vars:     map[string]string{},
	}
	cfg := StepConfig{
		MatchSxFy: "S2F38",
		NodeVariables: []FlowVariable{
			{Name: "ack", IndexPath: ""},
		},
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "0", TargetStepIdx: 2},
		},
	}

	nodeVars := exec.extractReceiveVariables(cfg)
	if nodeVars["ack"] != "0b0" {
		t.Fatalf("ack = %q, want 0b0", nodeVars["ack"])
	}
	nextIdx, matched, err := exec.nextIdxByRules(cfg, nodeVars, 4)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}
	if nextIdx != 2 {
		t.Fatalf("nextIdx = %d, want 2", nextIdx)
	}
}

func TestReceiveRuleMatchesScalarRootAckWithZeroIndexPath(t *testing.T) {
	exec := &flowExec{
		lastRecv: "S2F36\n<B [1] 0x04>\n.",
		vars:     map[string]string{},
	}
	cfg := StepConfig{
		MatchSxFy: "S2F36",
		NodeVariables: []FlowVariable{
			{Name: "ack", IndexPath: "0"},
		},
		Rules: []MatchRule{
			{Operator: "equals", Variable: "ack", Value: "4", TargetStepIdx: 4},
		},
	}

	nodeVars := exec.extractReceiveVariables(cfg)
	if nodeVars["ack"] != "0b100" {
		t.Fatalf("ack = %q, want 0b100", nodeVars["ack"])
	}
	nextIdx, matched, err := exec.nextIdxByRules(cfg, nodeVars, 8)
	if err != nil {
		t.Fatalf("nextIdxByRules returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}
	if nextIdx != 4 {
		t.Fatalf("nextIdx = %d, want 4", nextIdx)
	}
}
