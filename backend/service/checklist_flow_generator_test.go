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
