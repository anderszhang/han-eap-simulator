package service

import (
	"encoding/json"
	"testing"

	"hh_eap_simualator/models"
)

func TestBindSendStepConfigPrefersCurrentFolderSameName(t *testing.T) {
	g := &ChecklistFlowGenerator{}
	step := models.FlowStepRequest{
		Type: "send",
		Name: "S2F23 define Report",
		Config: `{
			"sml": "template-content",
			"smlId": 10,
			"smlName": "SML demo/04.Trace/S2F23 W define Report",
			"smlRef": {
				"path": "SML demo/04.Trace/S2F23 W define Report",
				"name": "S2F23 W define Report"
			}
		}`,
	}
	files := []generatedSMLFile{
		{ID: 22, Name: "Generated SML/04.Trace/S2F23 W define Report", Base: "S2F23 W define Report", Content: "current-folder-content"},
	}

	config, matched, err := g.bindSendStepConfig(step, files)
	if err != nil {
		t.Fatalf("bindSendStepConfig returned error: %v", err)
	}
	if !matched {
		t.Fatal("bindSendStepConfig matched = false, want true")
	}
	if config["sml"] != "current-folder-content" {
		t.Fatalf("sml = %q, want current folder content", config["sml"])
	}
	if config["smlId"] != 22 {
		t.Fatalf("smlId = %v, want 22", config["smlId"])
	}
	if config["smlName"] != "S2F23 W define Report" {
		t.Fatalf("smlName = %q, want current folder file base", config["smlName"])
	}
	if _, exists := config["smlRef"]; exists {
		t.Fatal("smlRef should be removed after binding current folder file")
	}
}

func TestBindSendStepConfigKeepsTemplateWhenNoCurrentFolderMatch(t *testing.T) {
	g := &ChecklistFlowGenerator{}
	step := models.FlowStepRequest{
		Type:   "send",
		Name:   "S2F23 define Report",
		Config: `{"sml":"template-content","smlId":10,"smlName":"SML demo/04.Trace/S2F23 define Report"}`,
	}

	config, matched, err := g.bindSendStepConfig(step, []generatedSMLFile{
		{ID: 22, Name: "Generated SML/04.Trace/S2F23 Other", Base: "S2F23 Other", Content: "other-content"},
	})
	if err != nil {
		t.Fatalf("bindSendStepConfig returned error: %v", err)
	}
	if matched {
		t.Fatal("bindSendStepConfig matched = true, want false")
	}

	var raw map[string]any
	if err := json.Unmarshal([]byte(step.Config), &raw); err != nil {
		t.Fatalf("invalid test config: %v", err)
	}
	if config["sml"] != raw["sml"] || config["smlName"] != raw["smlName"] {
		t.Fatalf("template config changed unexpectedly: %#v", config)
	}
}

func TestQueryVIDBindingBuildsS1F3FromChecklistVIDs(t *testing.T) {
	step := models.FlowStepRequest{
		Type: "send",
		Name: "S1F3 W Accessmode",
		Config: `{
			"sml": "template-content",
			"binding": {
				"kind": "queryVid",
				"keywords": ["accessmode", "accesmode"]
			}
		}`,
	}
	ctx := checklistFlowBindingContext{
		VIDType: "U4",
		VIDs: []models.ChecklistVID{
			{Name: "LP1Accessmode", VID: 1500},
			{Name: "LP2Accesmode", VID: 1501},
			{Name: "Controlstate", VID: 1600},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}

	wantSML := "S1F3 W\n<L\n\t<U4 1500>\n\t<U4 1501>\n>\n."
	if config["sml"] != wantSML {
		t.Fatalf("sml mismatch\nwant:\n%s\ngot:\n%s", wantSML, config["sml"])
	}
	if config["smlName"] != "S1F3 W Accessmode" {
		t.Fatalf("smlName = %q, want S1F3 W Accessmode", config["smlName"])
	}
}

func TestQueryVIDBindingInfersKnownVIDFromStepName(t *testing.T) {
	step := models.FlowStepRequest{
		Type:   "send",
		Name:   "S1F3 W Controlstate",
		Config: `{"binding":{"kind":"queryVid"}}`,
	}
	ctx := checklistFlowBindingContext{
		VIDType: "U2",
		VIDs: []models.ChecklistVID{
			{Name: "Controlstate", VID: 2000},
			{Name: "Transferstate", VID: 2001},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	wantSML := "S1F3 W\n<L\n\t<U2 2000>\n>\n."
	if config["sml"] != wantSML {
		t.Fatalf("sml mismatch\nwant:\n%s\ngot:\n%s", wantSML, config["sml"])
	}
}

func TestEventBindingBuildsS6F11FromChecklistLinks(t *testing.T) {
	step := models.FlowStepRequest{
		Type:   "send",
		Name:   "Carrier Arrived",
		Config: `{"binding":{"kind":"event","ceid":"CarrierArrived"}}`,
	}
	ctx := checklistFlowBindingContext{
		DATAIDType: "U2",
		CEIDType:   "U4",
		RPTIDType:  "U2",
		CEIDs: []models.ChecklistCEID{
			{Name: "CarrierArrived", CEID: 20029, Links: "CarrierInfo"},
		},
		RPTIDs: []models.ChecklistRPTID{
			{Name: "CarrierInfo", RPTID: 8702, Links: "CarrierID,PortID"},
		},
		VIDs: []models.ChecklistVID{
			{Name: "CarrierID", VID: 3001, Format: "A", Value: ""},
			{Name: "PortID", VID: 3002, Format: "U1", Value: "3"},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	wantSML := "S6F11 W\n<L\n\t<U2 0>\n\t<U4 20029>\n\t<L\n\t\t<L\n\t\t\t<U2 8702>\n\t\t\t<L\n\t\t\t\t<A \"{CarrierID}\">\n\t\t\t\t<U1 3>\n\t\t\t>\n\t\t>\n\t>\n>."
	if config["sml"] != wantSML {
		t.Fatalf("sml mismatch\nwant:\n%s\ngot:\n%s", wantSML, config["sml"])
	}
}

func TestReceiveEventBindingBuildsCEIDRuleAndVIDPaths(t *testing.T) {
	step := models.FlowStepRequest{
		Type:   "receive",
		Name:   "Wait Carrier Arrived",
		Config: `{"binding":{"kind":"receiveEvent","ceid":"CarrierArrived","extractVids":["CarrierID"]}}`,
	}
	ctx := checklistFlowBindingContext{
		StepIndex:  2,
		TotalSteps: 5,
		CEIDs: []models.ChecklistCEID{
			{Name: "CarrierArrived", CEID: 20029, Links: "CarrierInfo"},
		},
		RPTIDs: []models.ChecklistRPTID{
			{Name: "CarrierInfo", RPTID: 8702, Links: "CarrierID,PortID"},
		},
		VIDs: []models.ChecklistVID{
			{Name: "CarrierID", VID: 3001, Format: "A"},
			{Name: "PortID", VID: 3002, Format: "U1"},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	if config["matchSxFy"] != "S6F11" {
		t.Fatalf("matchSxFy = %q, want S6F11", config["matchSxFy"])
	}
	rules := config["rules"].([]any)
	rule := rules[0].(map[string]any)
	if rule["value"] != "20029" || int(rule["targetStepIdx"].(float64)) != 3 {
		t.Fatalf("unexpected rule: %#v", rule)
	}
	flowVars := config["flowVariables"].([]any)
	flowVar := flowVars[0].(map[string]any)
	if flowVar["name"] != "CarrierID" || flowVar["indexPath"] != "2,0,1,0" {
		t.Fatalf("unexpected flow variable: %#v", flowVar)
	}
}

func TestReceiveEventBindingFallsBackToStepNameWhenTemplateCEIDIsOldNumber(t *testing.T) {
	step := models.FlowStepRequest{
		Type: "receive",
		Name: "E87_Carrier_03_WaitingForHost",
		Config: `{
			"matchSxFy":"S6F11",
			"rules":[{"operator":"equals","variable":"Action","value":"20029","targetStepIdx":1}],
			"nodeVariables":[{"name":"Action","indexPath":"1"}],
			"flowVariables":[{"name":"CarrierID","indexPath":"2,2,1,0"}],
			"binding":{"kind":"receiveEvent","ceid":"20029","ceidVariable":"Action","targetStepIdx":1,"extractVids":["CarrierID"]}
		}`,
	}
	ctx := checklistFlowBindingContext{
		StepIndex:  0,
		TotalSteps: 3,
		CEIDs: []models.ChecklistCEID{
			{Name: "E87_Carrier_03_WaitingForHost", CEID: 100060, Links: "Report_Carrier"},
		},
		RPTIDs: []models.ChecklistRPTID{
			{Name: "Report_Carrier", RPTID: 87002, Links: "CarrierID"},
		},
		VIDs: []models.ChecklistVID{
			{Name: "CarrierID", VID: 3001, Format: "A"},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	rules := config["rules"].([]any)
	rule := rules[0].(map[string]any)
	if rule["value"] != "100060" {
		t.Fatalf("rule value = %q, want 100060", rule["value"])
	}
}

func TestReceiveEventBindingInfersCEIDFromStepNameWhenBindingCEIDIsEmpty(t *testing.T) {
	step := models.FlowStepRequest{
		Type: "receive",
		Name: " E87_Carrier_03_WaitingForHost",
		Config: `{
			"matchSxFy":"S6F11",
			"rules":[{"operator":"equals","variable":"Action","value":"20029","targetStepIdx":1}],
			"nodeVariables":[{"name":"Action","indexPath":"1"}],
			"flowVariables":[{"name":"CarrierID","indexPath":"2,2,1,0"}],
			"smlName":"02_E87_Carrier_03_WaitingForHost",
			"binding":{"kind":"receiveEvent","ceidVariable":"Action","targetStepIdx":1,"extractVids":["CarrierID"]}
		}`,
	}
	ctx := checklistFlowBindingContext{
		StepIndex:  0,
		TotalSteps: 3,
		CEIDs: []models.ChecklistCEID{
			{Name: "E87_Carrier_03_WaitingForHost", CEID: 100060, Links: "Report_Carrier"},
		},
		RPTIDs: []models.ChecklistRPTID{
			{Name: "Report_Carrier", RPTID: 87002, Links: "CarrierID"},
		},
		VIDs: []models.ChecklistVID{
			{Name: "CarrierID", VID: 3001, Format: "A"},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	rules := config["rules"].([]any)
	rule := rules[0].(map[string]any)
	if rule["value"] != "100060" {
		t.Fatalf("rule value = %q, want 100060", rule["value"])
	}
}

func TestReceiveEventBindingMatchesWFHAliasFromSMLName(t *testing.T) {
	step := models.FlowStepRequest{
		Type: "receive",
		Name: "ReceiveSlotMapWFH",
		Config: `{
			"matchSxFy":"S6F11",
			"rules":[{"operator":"equals","variable":"Action","value":"20033","targetStepIdx":3}],
			"nodeVariables":[{"name":"Action","indexPath":"1"}],
			"smlName":"04_E87_Carrier_14_SlotMapNotReadToWFH",
			"binding":{"kind":"receiveEvent","ceid":"20033","ceidVariable":"Action","targetStepIdx":3}
		}`,
	}
	ctx := checklistFlowBindingContext{
		StepIndex:  2,
		TotalSteps: 5,
		CEIDs: []models.ChecklistCEID{
			{Name: "E87_Carrier_14_SlotMapNotReadToWaitingForHost", CEID: 100070, Links: "Report_Carrier"},
		},
		RPTIDs: []models.ChecklistRPTID{
			{Name: "Report_Carrier", RPTID: 87002, Links: "CarrierID"},
		},
		VIDs: []models.ChecklistVID{
			{Name: "CarrierID", VID: 3001, Format: "A"},
		},
	}

	resolved, matched, err := resolveChecklistFlowStep(step, ctx)
	if err != nil {
		t.Fatalf("resolveChecklistFlowStep returned error: %v", err)
	}
	if !matched {
		t.Fatal("matched = false, want true")
	}

	config := map[string]any{}
	if err := json.Unmarshal([]byte(resolved.Config), &config); err != nil {
		t.Fatalf("invalid resolved config: %v", err)
	}
	rules := config["rules"].([]any)
	rule := rules[0].(map[string]any)
	if rule["value"] != "100070" {
		t.Fatalf("rule value = %q, want 100070", rule["value"])
	}
}
