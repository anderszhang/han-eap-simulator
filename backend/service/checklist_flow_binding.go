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
	RPTIDs     []models.ChecklistRPTID
	CEIDs      []models.ChecklistCEID
	StepIndex  int
	TotalSteps int
	DATAIDType string
	VIDType    string
	RPTIDType  string
	CEIDType   string
}

type flowStepBinding struct {
	Kind          string   `json:"kind"`
	Name          string   `json:"name"`
	Names         []string `json:"names"`
	CEID          string   `json:"ceid"`
	CEIDName      string   `json:"ceidName"`
	CEIDVariable  string   `json:"ceidVariable"`
	DataID        string   `json:"dataId"`
	VIDName       string   `json:"vidName"`
	VIDNames      []string `json:"vidNames"`
	ExtractVIDs   []string `json:"extractVids"`
	Keywords      []string `json:"keywords"`
	TargetStepIdx *int     `json:"targetStepIdx"`
}

type flowStepBindingResolver interface {
	Supports(step models.FlowStepRequest, binding flowStepBinding) bool
	Resolve(step models.FlowStepRequest, binding flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error)
}

func checklistFlowBindingResolvers() []flowStepBindingResolver {
	return []flowStepBindingResolver{
		eventBindingResolver{},
		receiveEventBindingResolver{},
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

type eventBindingResolver struct{}

func (eventBindingResolver) Supports(step models.FlowStepRequest, binding flowStepBinding) bool {
	return step.Type == "send" && strings.EqualFold(binding.Kind, "event")
}

func (eventBindingResolver) Resolve(step models.FlowStepRequest, binding flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error) {
	config, err := flowStepConfigMap(step)
	if err != nil {
		return step, false, fmt.Errorf("invalid event config: %w", err)
	}

	ceid, reports, err := eventBindingReports(step, config, binding, ctx)
	if err != nil {
		return step, false, err
	}

	config["sml"] = buildS6F11Event(binding, ctx, ceid, reports)
	config["smlName"] = eventSMLName(step, binding, ceid)
	delete(config, "smlId")
	delete(config, "smlRef")
	return setFlowStepConfig(step, config), true, nil
}

type receiveEventBindingResolver struct{}

func (receiveEventBindingResolver) Supports(step models.FlowStepRequest, binding flowStepBinding) bool {
	return step.Type == "receive" && strings.EqualFold(binding.Kind, "receiveEvent")
}

func (receiveEventBindingResolver) Resolve(step models.FlowStepRequest, binding flowStepBinding, ctx checklistFlowBindingContext) (models.FlowStepRequest, bool, error) {
	config, err := flowStepConfigMap(step)
	if err != nil {
		return step, false, fmt.Errorf("invalid receiveEvent config: %w", err)
	}

	ceid, reports, err := eventBindingReports(step, config, binding, ctx)
	if err != nil {
		return step, false, err
	}

	ceidVariable := binding.CEIDVariable
	if strings.TrimSpace(ceidVariable) == "" {
		ceidVariable = "CEID"
	}
	targetStepIdx := ctx.StepIndex + 1
	if binding.TargetStepIdx != nil {
		targetStepIdx = *binding.TargetStepIdx
	} else if existing := firstRuleTarget(config); existing >= 0 {
		targetStepIdx = existing
	} else if existing := intConfig(config, "defaultStepIdx"); existing >= 0 {
		targetStepIdx = existing
	}
	if targetStepIdx < 0 || targetStepIdx >= ctx.TotalSteps {
		return step, false, fmt.Errorf("receiveEvent targetStepIdx %d is out of range (0-%d)", targetStepIdx, ctx.TotalSteps-1)
	}

	config["matchSxFy"] = "S6F11"
	config["nodeVariables"] = []map[string]string{{"name": ceidVariable, "indexPath": "1"}}
	config["flowVariables"] = receiveEventVIDVariables(binding, reports)
	config["rules"] = []map[string]interface{}{{
		"operator":      "equals",
		"variable":      ceidVariable,
		"value":         fmt.Sprintf("%d", ceid.CEID),
		"targetStepIdx": targetStepIdx,
	}}
	delete(config, "defaultStepIdx")
	return setFlowStepConfig(step, config), true, nil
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

type eventReport struct {
	RPTID models.ChecklistRPTID
	VIDs  []models.ChecklistVID
}

func eventBindingReports(step models.FlowStepRequest, config map[string]interface{}, binding flowStepBinding, ctx checklistFlowBindingContext) (models.ChecklistCEID, []eventReport, error) {
	ceidCandidates := eventCEIDCandidates(step, config, binding)
	if len(ceidCandidates) == 0 {
		return models.ChecklistCEID{}, nil, fmt.Errorf("%s binding requires ceid", binding.Kind)
	}
	ceid, ok := findCEIDByCandidates(ctx.CEIDs, ceidCandidates)
	if !ok {
		return models.ChecklistCEID{}, nil, fmt.Errorf("CEID %q not found in checklist", strings.Join(ceidCandidates, ", "))
	}

	reportNames := parseNames(ceid.Links)
	if len(binding.Names) > 0 && binding.CEID != "" {
		reportNames = binding.Names
	}
	reports := make([]eventReport, 0, len(reportNames))
	for _, reportName := range reportNames {
		rptid, ok := findRPTID(ctx.RPTIDs, reportName)
		if !ok {
			return models.ChecklistCEID{}, nil, fmt.Errorf("RPTID %q linked by CEID %s not found", reportName, ceid.Name)
		}
		vids := make([]models.ChecklistVID, 0)
		for _, vidName := range parseNames(rptid.Links) {
			vid, ok := findVID(ctx.VIDs, vidName)
			if !ok {
				return models.ChecklistCEID{}, nil, fmt.Errorf("VID %q linked by RPTID %s not found", vidName, rptid.Name)
			}
			vids = append(vids, vid)
		}
		reports = append(reports, eventReport{RPTID: rptid, VIDs: vids})
	}
	if len(reports) == 0 {
		return models.ChecklistCEID{}, nil, fmt.Errorf("CEID %s has no linked RPTIDs", ceid.Name)
	}
	return ceid, reports, nil
}

func eventCEIDCandidates(step models.FlowStepRequest, config map[string]interface{}, binding flowStepBinding) []string {
	values := []string{
		binding.CEID,
		binding.CEIDName,
		binding.Name,
		step.Name,
		stringConfig(config, "smlName"),
	}
	return compactStrings(values...)
}

func findCEIDByCandidates(items []models.ChecklistCEID, candidates []string) (models.ChecklistCEID, bool) {
	var numericCandidates []string
	var nameCandidates []string
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if isDigits(candidate) {
			numericCandidates = append(numericCandidates, candidate)
			continue
		}
		nameCandidates = append(nameCandidates, candidate)
	}

	for _, candidate := range append(numericCandidates, nameCandidates...) {
		if ceid, ok := findCEID(items, candidate); ok {
			return ceid, true
		}
	}

	for _, candidate := range nameCandidates {
		key := normalizeName(candidate)
		expandedKey := normalizeEventAlias(key)
		for _, item := range items {
			itemKey := normalizeEventAlias(normalizeName(item.Name))
			if eventNameMatches(expandedKey, itemKey) {
				return item, true
			}
		}
	}

	return models.ChecklistCEID{}, false
}

func eventNameMatches(candidate, item string) bool {
	if candidate == "" || item == "" {
		return false
	}
	return strings.HasSuffix(candidate, item) ||
		strings.HasSuffix(item, candidate) ||
		strings.Contains(candidate, item) ||
		strings.Contains(item, candidate)
}

func normalizeEventAlias(value string) string {
	replacements := []struct {
		old string
		new string
	}{
		{"wfh", "waitingforhost"},
		{"verifyok", "verificationok"},
		{"verifyfailed", "verificationfailed"},
		{"verifyfail", "verificationfailed"},
	}
	for _, replacement := range replacements {
		value = strings.ReplaceAll(value, replacement.old, replacement.new)
	}
	return value
}

func stringConfig(config map[string]interface{}, key string) string {
	if config == nil {
		return ""
	}
	value, ok := config[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func buildS6F11Event(binding flowStepBinding, ctx checklistFlowBindingContext, ceid models.ChecklistCEID, reports []eventReport) string {
	dataID := strings.TrimSpace(binding.DataID)
	if dataID == "" {
		dataID = "0"
	}

	var b strings.Builder
	b.WriteString("S6F11 W\n<L\n")
	b.WriteString(fmt.Sprintf("%s<%s %s>\n", indent(1), ifEmpty(ctx.DATAIDType, "U4"), dataID))
	b.WriteString(fmt.Sprintf("%s<%s %d>\n", indent(1), ifEmpty(ctx.CEIDType, "U4"), ceid.CEID))
	b.WriteString(indent(1) + "<L\n")
	for _, report := range reports {
		b.WriteString(indent(2) + "<L\n")
		b.WriteString(fmt.Sprintf("%s<%s %d>\n", indent(3), ifEmpty(ctx.RPTIDType, "U4"), report.RPTID.RPTID))
		b.WriteString(indent(3) + "<L\n")
		for _, vid := range report.VIDs {
			b.WriteString(indent(4) + buildVIDValueItem(vid) + "\n")
		}
		b.WriteString(indent(3) + ">\n")
		b.WriteString(indent(2) + ">\n")
	}
	b.WriteString(indent(1) + ">\n")
	b.WriteString(">.")
	return b.String()
}

func buildVIDValueItem(vid models.ChecklistVID) string {
	format := strings.TrimSpace(vid.Format)
	if format == "" {
		format = "A"
	}
	value := strings.TrimSpace(vid.Value)
	if value == "" {
		value = "{" + vid.Name + "}"
	}
	if strings.HasPrefix(strings.ToUpper(format), "L:") {
		innerType := strings.TrimSpace(format[2:])
		if innerType == "" {
			innerType = "A"
		}
		var b strings.Builder
		b.WriteString("<L\n")
		for _, item := range parseNames(value) {
			b.WriteString(indent(5) + formatScalarItem(innerType, item) + "\n")
		}
		b.WriteString(indent(4) + ">")
		return b.String()
	}
	return formatScalarItem(format, value)
}

func formatScalarItem(format string, value string) string {
	format = strings.TrimSpace(format)
	switch strings.ToUpper(format) {
	case "A":
		return fmt.Sprintf("<A %q>", strings.Trim(value, `"'`))
	case "BOOLEAN", "BOOL":
		if strings.EqualFold(value, "true") || value == "1" {
			return "<Boolean True>"
		}
		if strings.EqualFold(value, "false") || value == "0" {
			return "<Boolean False>"
		}
		return fmt.Sprintf("<Boolean %s>", value)
	default:
		return fmt.Sprintf("<%s %s>", format, value)
	}
}

func receiveEventVIDVariables(binding flowStepBinding, reports []eventReport) []map[string]string {
	wanted := map[string]bool{}
	for _, name := range binding.ExtractVIDs {
		wanted[normalizeName(name)] = true
	}
	if len(wanted) == 0 {
		for _, name := range binding.VIDNames {
			wanted[normalizeName(name)] = true
		}
	}

	var vars []map[string]string
	for reportIdx, report := range reports {
		for vidIdx, vid := range report.VIDs {
			if len(wanted) > 0 && !wanted[normalizeName(vid.Name)] {
				continue
			}
			vars = append(vars, map[string]string{
				"name":      vid.Name,
				"indexPath": fmt.Sprintf("2,%d,1,%d", reportIdx, vidIdx),
			})
		}
	}
	return vars
}

func eventSMLName(step models.FlowStepRequest, binding flowStepBinding, ceid models.ChecklistCEID) string {
	if binding.Name != "" {
		return binding.Name
	}
	return firstNonEmpty(strings.TrimSuffix(path.Base(step.Name), ".sml"), ceid.Name)
}

func firstRuleTarget(config map[string]interface{}) int {
	rules, ok := config["rules"].([]interface{})
	if !ok || len(rules) == 0 {
		return -1
	}
	rule, ok := rules[0].(map[string]interface{})
	if !ok {
		return -1
	}
	return intConfig(rule, "targetStepIdx")
}

func intConfig(config map[string]interface{}, key string) int {
	switch v := config[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return -1
	}
}

func findCEID(items []models.ChecklistCEID, name string) (models.ChecklistCEID, bool) {
	key := normalizeName(name)
	for _, item := range items {
		if normalizeName(item.Name) == key || fmt.Sprintf("%d", item.CEID) == strings.TrimSpace(name) {
			return item, true
		}
	}
	return models.ChecklistCEID{}, false
}

func findRPTID(items []models.ChecklistRPTID, name string) (models.ChecklistRPTID, bool) {
	key := normalizeName(name)
	for _, item := range items {
		if normalizeName(item.Name) == key || fmt.Sprintf("%d", item.RPTID) == strings.TrimSpace(name) {
			return item, true
		}
	}
	return models.ChecklistRPTID{}, false
}

func findVID(items []models.ChecklistVID, name string) (models.ChecklistVID, bool) {
	key := normalizeName(name)
	for _, item := range items {
		if normalizeName(item.Name) == key || fmt.Sprintf("%d", item.VID) == strings.TrimSpace(name) {
			return item, true
		}
	}
	return models.ChecklistVID{}, false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
