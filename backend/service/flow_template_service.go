package service

import (
	"database/sql"
	"encoding/json"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type FlowTemplateService struct {
	repo *repository.FlowTemplateRepository
}

func NewFlowTemplateService(db *sql.DB) *FlowTemplateService {
	return &FlowTemplateService{repo: repository.NewFlowTemplateRepository(db)}
}

func (s *FlowTemplateService) GetAll(params models.FlowTemplateQuery) ([]models.FlowTemplate, int, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	return s.repo.GetAll(params)
}

func (s *FlowTemplateService) GetByID(id int) (*models.FlowTemplate, error) {
	t, err := s.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("template not found")
		}
		return nil, err
	}
	return t, nil
}

func (s *FlowTemplateService) Create(req *models.FlowTemplateRequest, userID int) (int64, error) {
	stepsJSON, err := json.Marshal(req.Steps)
	if err != nil {
		return 0, err
	}

	// If a template with the same name exists, update it instead
	existing, err := s.repo.GetByName(req.Name)
	if err == nil && existing != nil {
		t := &models.FlowTemplate{
			ID:           existing.ID,
			Name:         req.Name,
			Description:  req.Description,
			CommMode:     req.CommMode,
			StepInterval: req.StepInterval,
			Edges:        req.Edges,
			Steps:        string(stepsJSON),
		}
		if err := s.repo.Update(t); err != nil {
			return 0, err
		}
		return int64(existing.ID), nil
	}

	t := &models.FlowTemplate{
		Name:         req.Name,
		Description:  req.Description,
		CommMode:     req.CommMode,
		StepInterval: req.StepInterval,
		Edges:        req.Edges,
		Steps:        string(stepsJSON),
		UserID:       userID,
	}
	return s.repo.Create(t)
}

func (s *FlowTemplateService) Update(id int, req *models.FlowTemplateRequest) error {
	stepsJSON, err := json.Marshal(req.Steps)
	if err != nil {
		return err
	}
	t := &models.FlowTemplate{
		ID:           id,
		Name:         req.Name,
		Description:  req.Description,
		CommMode:     req.CommMode,
		StepInterval: req.StepInterval,
		Edges:        req.Edges,
		Steps:        string(stepsJSON),
	}
	return s.repo.Update(t)
}

func (s *FlowTemplateService) Delete(id int) error {
	return s.repo.Delete(id)
}
