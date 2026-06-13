package service

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"hh_eap_simualator/models"
)

type checklistFlowBindingContext struct {
	Checklist  *models.Checklist
	Template   *models.FlowTemplate
	FolderName string
	SMLFiles   []generatedSMLFile
	VIDs       []models.ChecklistVID
	VIDType    string
}

type flowStepBinding struct {
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Names    []string `json:"names"`
	VIDName  string   `json:"vidName"`
	VIDNames []string `json:"vidNames"`
	Keywords []string `json:"keywords"`
}

type flowStepBindingResolver interface {
	Supports(step models.FlowStepRequest, binding flowStepBinding) bool
	Resolve(step models.FlowStepRequest, binding flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error)
}

func checklistFlowBindingResolvers() []flowStepBindingResolver {
	return []flowStepBindingResolver{
		queryVIDBindingResolver{},
		sendSMLByNameBindingResolver{},
	}
}

func parseFlowStepBinding(config map[string]interface{}) flowStepBinding {
	raw, ok := config["binding"]
	if !ok || raw == nil {
		return flowStepBinding{}
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return flowStepBinding{}
	}
	var binding flowStepBinding
	if err := json.Unmarshal(b, &binding); err != nil {
		return flowStepBinding{}
	}
	binding.Kind = strings.TrimSpace(binding.Kind)
	return binding
}

func flowStepConfigMap(step models.FlowStepRequest) (map[string]interface{}, error) {
	config := map[string]interface{}{}
	if strings.TrimSpace(step.Config) == "" {
		return config, nil
	}
	if err := json.Unmarshal([]byte(step.Config), &config); err != nil {
		return nil, err
	}
	return config, nil
}

func setFlowStepConfig(step models.FlowStepRequest, config map[string]interface{}) models.FlowStepRequest {
	configBytes, _ := json.Marshal(config)
	step.Config = string(configBytes)
	return step
}

func resolveChecklistFlowStep(step models.FlowStepRequest, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error) {
	config, err := flowStepConfigMap(step)
	if err != nil {
		return step, false, fmt.Errorf("invalid step config: %w", err)
	}
	binding := parseFlowStepBinding(config)
	for _, resolver := range checklistFlowBindingResolvers() {
		if resolver.Supports(step, binding) {
			return resolver.Resolve(step, binding, ctx)
		}
	}
	return step, false, nil
}

type sendSMLByNameBindingResolver struct{}

func (sendSMLByNameBindingResolver) Supports(step models.FlowStepRequest, binding flowStepBinding) bool {
	if step.Type != "send" {
		return false
	}
	return binding.Kind == "" || strings.EqualFold(binding.Kind, "sendSmlByName")
}

func (sendSMLByNameBindingResolver) Resolve(step models.FlowStepRequest, _ flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error) {
	config, err := flowStepConfigMap(step)
	if err != nil {
		return step, false, fmt.Errorf("invalid send config: %w", err)
	}

	var typed sendStepConfig
	_ = json.Unmarshal([]byte(step.Config), &typed)

	if file, ok := matchGeneratedSML(candidatesForSendStep(step, typed), ctx.SMLFiles); ok {
		config["sml"] = file.Content
		config["smlId"] = file.ID
		config["smlName"] = file.Base
		delete(config, "smlRef")
		return setFlowStepConfig(step, config), true, nil
	}

	if strings.TrimSpace(typed.SML) == "" {
		return step, false, fmt.Errorf("send step has no SML and no generated SML match")
	}
	return setFlowStepConfig(step, config), false, nil
}

type queryVIDBindingResolver struct{}

func (queryVIDBindingResolver) Supports(step models.FlowStepRequest, binding flowStepBinding) bool {
	return step.Type == "send" && strings.EqualFold(binding.Kind, "queryVid")
}

func (queryVIDBindingResolver) Resolve(step models.FlowStepRequest, binding flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error) {
	config, err := flowStepConfigMap(step)
	if err != nil {
		return step, false, fmt.Errorf("invalid queryVid config: %w", err)
	}

	keywords := queryVIDKeywords(step, binding)
	if len(keywords) == 0 {
		return step, false, fmt.Errorf("queryVid binding requires keywords or VID names")
	}

	vids := filterVIDsByName(ctx.VIDs, keywords...)
	if len(vids) == 0 {
		return step, false, fmt.Errorf("queryVid binding matched no VIDs for %s", strings.Join(keywords, ", "))
	}

	config["sml"] = buildS1F3(vids, ifEmpty(ctx.VIDType, "U4"))
	config["smlName"] = queryVIDSMLName(step, binding)
	delete(config, "smlId")
	delete(config, "smlRef")
	return setFlowStepConfig(step, config), true, nil
}

func queryVIDKeywords(step models.FlowStepRequest, binding flowStepBinding) []string {
	values := append([]string{}, binding.Keywords...)
	values = append(values, binding.VIDName)
	values = append(values, binding.VIDNames...)
	values = append(values, binding.Name)
	values = append(values, binding.Names...)
	if len(compactStrings(values...)) == 0 {
		values = append(values, inferQueryVIDKeywords(step)...)
	}

	normalized := make([]string, 0, len(values))
	for _, value := range compactStrings(values...) {
		normalized = append(normalized, normalizeName(value))
		if strings.Contains(strings.ToLower(value), "accessmode") {
			normalized = append(normalized, "accesmode")
		}
	}
	return compactStrings(normalized...)
}

func inferQueryVIDKeywords(step models.FlowStepRequest) []string {
	name := normalizeName(strings.TrimSuffix(path.Base(step.Name), ".sml"))
	switch {
	case strings.Contains(name, "accessmode") || strings.Contains(name, "accesmode"):
		return []string{"accessmode", "accesmode"}
	case strings.Contains(name, "cjavailable"):
		return []string{"cjavailable"}
	case strings.Contains(name, "controlstate"):
		return []string{"controlstate"}
	case strings.Contains(name, "transferstate"):
		return []string{"transferstate"}
	default:
		return nil
	}
}

func queryVIDSMLName(step models.FlowStepRequest, binding flowStepBinding) string {
	if binding.Name != "" {
		return binding.Name
	}
	if len(binding.Names) > 0 && binding.Names[0] != "" {
		return binding.Names[0]
	}
	return strings.TrimSuffix(path.Base(step.Name), ".sml")
}
