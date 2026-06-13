package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type ChecklistFlowGenerator struct {
	checklistRepo *repository.ChecklistRepository
	flowService   *FlowService
	templateRepo  *repository.FlowTemplateRepository
	smlGenerator  *SMLGenerator
	smlRepo       *repository.SMLRepository
}

func NewChecklistFlowGenerator(db *sql.DB, flowService *FlowService, smlGenerator *SMLGenerator) *ChecklistFlowGenerator {
	return &ChecklistFlowGenerator{
		checklistRepo: repository.NewChecklistRepository(db),
		flowService:   flowService,
		templateRepo:  repository.NewFlowTemplateRepository(db),
		smlGenerator:  smlGenerator,
		smlRepo:       repository.NewSMLRepository(db),
	}
}

type generatedSMLFile struct {
	ID      int
	Name    string
	Base    string
	Content string
}

type sendStepConfig struct {
	SML     string `json:"sml"`
	SMLID   int    `json:"smlId"`
	SMLName string `json:"smlName"`
	SMLRef  struct {
		Path string `json:"path"`
		Name string `json:"name"`
	} `json:"smlRef"`
}

func (g *ChecklistFlowGenerator) Generate(checklistID int, req *models.ChecklistGenerateFlowRequest, userID int) (*models.ChecklistGenerateFlowResponse, error) {
	if req.SourceFolder == "" {
		req.SourceFolder = "SML demo"
	}
	smlMode := strings.TrimSpace(strings.ToLower(req.SMLMode))
	if smlMode == "" {
		smlMode = "generate"
	}
	if smlMode != "generate" && smlMode != "existing" {
		return nil, fmt.Errorf("invalid smlMode: %s", req.SMLMode)
	}

	checklist, err := g.checklistRepo.GetByID(checklistID, userID)
	if err != nil {
		return nil, fmt.Errorf("load checklist: %w", err)
	}
	if req.FolderName == "" {
		req.FolderName = checklist.Name
	}

	tpl, err := g.templateRepo.GetByID(req.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("load template: %w", err)
	}

	var templateSteps []models.FlowStepRequest
	if err := json.Unmarshal([]byte(tpl.Steps), &templateSteps); err != nil {
		return nil, fmt.Errorf("parse template steps: %w", err)
	}
	if len(templateSteps) == 0 {
		return nil, fmt.Errorf("template has no steps")
	}
	vids, err := g.checklistRepo.GetVIDs(checklistID)
	if err != nil {
		return nil, fmt.Errorf("load VIDs: %w", err)
	}
	rptids, err := g.checklistRepo.GetRPTIDs(checklistID)
	if err != nil {
		return nil, fmt.Errorf("load RPTIDs: %w", err)
	}
	ceids, err := g.checklistRepo.GetCEIDs(checklistID)
	if err != nil {
		return nil, fmt.Errorf("load CEIDs: %w", err)
	}

	folderID, err := g.resolveSMLFolder(checklistID, req, userID, smlMode)
	if err != nil {
		return nil, err
	}

	smlFiles, err := g.loadGeneratedSMLFiles(int(folderID))
	if err != nil {
		return nil, fmt.Errorf("load generated SML files: %w", err)
	}

	var warnings []string
	boundSteps := 0
	steps := make([]models.FlowStepRequest, 0, len(templateSteps))
	replacements := checklistPlaceholders(checklist, req.FolderName, tpl.Name)
	bindingCtx := checklistFlowBindingContext{
		Checklist:  checklist,
		Template:   tpl,
		FolderName: req.FolderName,
		SMLFiles:   smlFiles,
		VIDs:       vids,
		RPTIDs:     rptids,
		CEIDs:      ceids,
		TotalSteps: len(templateSteps),
		DATAIDType: ifEmpty(checklist.DATAIDType, "U4"),
		VIDType:    ifEmpty(checklist.VIDType, "U4"),
		RPTIDType:  ifEmpty(checklist.RPTIDType, "U4"),
		CEIDType:   ifEmpty(checklist.CEIDType, "U4"),
	}

	for idx, step := range templateSteps {
		step.Name = replacePlaceholders(step.Name, replacements)
		step.Config = replacePlaceholders(step.Config, replacements)
		bindingCtx.StepIndex = idx

		resolvedStep, matched, err := resolveChecklistFlowStep(step, bindingCtx)
		if err != nil {
			return nil, fmt.Errorf("step %d (%s): %w", idx+1, step.Name, err)
		}
		if matched {
			boundSteps++
			step = resolvedStep
		} else if step.Type == "send" {
			warnings = append(warnings, fmt.Sprintf("step %d (%s): no generated SML match; kept template SML", idx+1, step.Name))
		}

		steps = append(steps, step)
	}

	flowReq := &models.FlowRequest{
		Name:         req.FlowName,
		Description:  fmt.Sprintf("Generated from checklist %s using template %s", checklist.Name, tpl.Name),
		StepInterval: tpl.StepInterval,
		CommMode:     tpl.CommMode,
		Edges:        tpl.Edges,
		Steps:        steps,
	}
	flowID, err := g.flowService.Create(flowReq, userID)
	if err != nil {
		return nil, fmt.Errorf("create flow: %w", err)
	}

	published := false
	if req.Publish {
		if err := g.flowService.Publish(int(flowID)); err != nil {
			warnings = append(warnings, fmt.Sprintf("publish failed: %s", err.Error()))
		} else {
			published = true
		}
	}

	return &models.ChecklistGenerateFlowResponse{
		FlowID:      flowID,
		FolderID:    folderID,
		BoundSteps:  boundSteps,
		TotalSteps:  len(steps),
		Warnings:    warnings,
		Published:   published,
		FlowName:    req.FlowName,
		FolderName:  req.FolderName,
		SMLMode:     smlMode,
		TemplateID:  req.TemplateID,
		ChecklistID: checklistID,
	}, nil
}

func (g *ChecklistFlowGenerator) resolveSMLFolder(checklistID int, req *models.ChecklistGenerateFlowRequest, userID int, smlMode string) (int64, error) {
	if smlMode == "existing" {
		folderID, exists, err := g.smlRepo.FindRootFolder(req.FolderName)
		if err != nil {
			return 0, fmt.Errorf("find SML folder: %w", err)
		}
		if !exists {
			return 0, fmt.Errorf("SML folder '%s' not found", req.FolderName)
		}
		return int64(folderID), nil
	}

	return g.smlGenerator.Generate(checklistID, req.FolderName, req.SourceFolder, req.Force, userID)
}

func (g *ChecklistFlowGenerator) loadGeneratedSMLFiles(folderID int) ([]generatedSMLFile, error) {
	nodes, err := g.smlRepo.GetDescendantSMLFiles(folderID)
	if err != nil {
		return nil, err
	}

	files := make([]generatedSMLFile, 0, len(nodes))
	for _, node := range nodes {
		base := strings.TrimSuffix(path.Base(node.Name), ".sml")
		files = append(files, generatedSMLFile{
			ID:      node.ID,
			Name:    node.Name,
			Base:    base,
			Content: node.Content,
		})
	}
	return files, nil
}

func (g *ChecklistFlowGenerator) bindSendStepConfig(step models.FlowStepRequest, files []generatedSMLFile) (map[string]interface{}, bool, error) {
	resolved, matched, err := (sendSMLByNameBindingResolver{}).Resolve(step, flowStepBinding{}, checklistFlowBindingContext{SMLFiles: files})
	if err != nil {
		return nil, false, err
	}
	config, err := flowStepConfigMap(resolved)
	if err != nil {
		return nil, false, err
	}
	if id, ok := config["smlId"].(float64); ok {
		config["smlId"] = int(id)
	}
	return config, matched, nil
}

func candidatesForSendStep(step models.FlowStepRequest, typed sendStepConfig) []string {
	return compactStrings(
		typed.SMLRef.Name,
		path.Base(typed.SMLRef.Path),
		typed.SMLName,
		path.Base(typed.SMLName),
		step.Name,
		path.Base(step.Name),
	)
}

func compactStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || value == "." {
			continue
		}
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, value)
	}
	return result
}

func matchGeneratedSML(candidates []string, files []generatedSMLFile) (generatedSMLFile, bool) {
	for _, candidate := range candidates {
		candidateName := normalizeSMLFileName(candidate)
		if candidateName == "" {
			continue
		}
		for _, file := range files {
			if normalizeSMLFileName(file.Base) == candidateName || normalizeSMLFileName(file.Name) == candidateName {
				return file, true
			}
		}
	}

	for _, candidate := range candidates {
		candidatePath := normalizeSMLPath(candidate)
		if candidatePath == "" {
			continue
		}
		for _, file := range files {
			filePath := normalizeSMLPath(file.Name)
			fileBase := normalizeSMLFileName(file.Base)
			if strings.HasSuffix(filePath, candidatePath) || strings.HasSuffix(filePath, "/"+candidatePath) || strings.Contains(candidatePath, fileBase) {
				return file, true
			}
		}
	}
	return generatedSMLFile{}, false
}

func normalizeSMLPath(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = trimSMLNameExt(s)
	s = strings.ReplaceAll(s, "\\", "/")
	for strings.Contains(s, "//") {
		s = strings.ReplaceAll(s, "//", "/")
	}
	return s
}

func normalizeSMLFileName(s string) string {
	s = strings.TrimSpace(strings.ToLower(path.Base(strings.ReplaceAll(s, "\\", "/"))))
	s = trimSMLNameExt(s)
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	fields := strings.Fields(s)
	if len(fields) >= 2 && strings.HasPrefix(fields[0], "s") && strings.Contains(fields[0], "f") && fields[1] == "w" {
		fields = append(fields[:1], fields[2:]...)
	}
	return strings.Join(fields, " ")
}

func trimSMLNameExt(s string) string {
	for _, ext := range []string{".sml", ".txt"} {
		s = strings.TrimSuffix(s, ext)
	}
	return s
}

func checklistPlaceholders(checklist *models.Checklist, folderName string, templateName string) map[string]string {
	return map[string]string{
		"ChecklistID":   fmt.Sprintf("%d", checklist.ID),
		"ChecklistName": checklist.Name,
		"Vendor":        checklist.Vendor,
		"Model":         checklist.Model,
		"FolderName":    folderName,
		"TemplateName":  templateName,
	}
}

func replacePlaceholders(value string, replacements map[string]string) string {
	for key, replacement := range replacements {
		value = strings.ReplaceAll(value, "{"+key+"}", replacement)
	}
	return value
}
