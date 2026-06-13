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
