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

	folderID, err := g.smlGenerator.Generate(checklistID, req.FolderName, req.SourceFolder, req.Force, userID)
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

	for idx, step := range templateSteps {
		step.Name = replacePlaceholders(step.Name, replacements)
		step.Config = replacePlaceholders(step.Config, replacements)

		if step.Type == "send" {
			config, matched, err := g.bindSendStepConfig(step, smlFiles)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): %w", idx+1, step.Name, err)
			}
			if matched {
				boundSteps++
				configBytes, _ := json.Marshal(config)
				step.Config = string(configBytes)
			} else {
				warnings = append(warnings, fmt.Sprintf("step %d (%s): no generated SML match; kept template SML", idx+1, step.Name))
			}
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
		TemplateID:  req.TemplateID,
		ChecklistID: checklistID,
	}, nil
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
	config := map[string]interface{}{}
	if strings.TrimSpace(step.Config) != "" {
		if err := json.Unmarshal([]byte(step.Config), &config); err != nil {
			return nil, false, fmt.Errorf("invalid send config: %w", err)
		}
	}

	var typed sendStepConfig
	_ = json.Unmarshal([]byte(step.Config), &typed)

	candidates := []string{
		typed.SMLRef.Path,
		typed.SMLRef.Name,
		typed.SMLName,
		step.Name,
	}
	for _, candidate := range candidates {
		if file, ok := matchGeneratedSML(candidate, files); ok {
			config["sml"] = file.Content
			config["smlId"] = file.ID
			config["smlName"] = file.Base
			delete(config, "smlRef")
			return config, true, nil
		}
	}

	if strings.TrimSpace(typed.SML) == "" {
		return config, false, fmt.Errorf("send step has no SML and no generated SML match")
	}
	return config, false, nil
}

func matchGeneratedSML(candidate string, files []generatedSMLFile) (generatedSMLFile, bool) {
	candidate = normalizeSMLName(candidate)
	if candidate == "" {
		return generatedSMLFile{}, false
	}

	for _, file := range files {
		if normalizeSMLName(file.Name) == candidate || normalizeSMLName(file.Base) == candidate {
			return file, true
		}
	}
	for _, file := range files {
		fileName := normalizeSMLName(file.Name)
		fileBase := normalizeSMLName(file.Base)
		if strings.HasSuffix(fileName, candidate) || strings.Contains(candidate, fileBase) || strings.Contains(fileName, candidate) {
			return file, true
		}
	}
	return generatedSMLFile{}, false
}

func normalizeSMLName(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimSuffix(s, ".sml")
	s = strings.ReplaceAll(s, "\\", "/")
	for strings.Contains(s, "//") {
		s = strings.ReplaceAll(s, "//", "/")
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
