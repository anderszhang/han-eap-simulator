package service

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"eap-simulator/models"
	"eap-simulator/repository"
)

type SecsRunner interface {
	GetStatus(engineID int) (string, error)
	ExecuteFlow(flowID int, engineID int, steps []models.FlowStep, onDone func())
	CancelFlow(flowID int)
	GetFlowStatus(flowID int) *models.FlowRunStatus
}

var secsRunner SecsRunner

func SetSecsRunner(r SecsRunner) {
	secsRunner = r
}

type FlowService struct {
	repo      *repository.FlowRepository
	mu        sync.RWMutex
	executors map[int]time.Time
}

func NewFlowService(db *sql.DB) *FlowService {
	return &FlowService{
		repo:      repository.NewFlowRepository(db),
		executors: make(map[int]time.Time),
	}
}

func (s *FlowService) GetAll(params models.FlowQuery) ([]models.Flow, int, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	return s.repo.GetAll(params)
}

func (s *FlowService) GetByID(id int) (*models.Flow, error) {
	flow, err := s.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("flow not found")
		}
		return nil, err
	}
	return flow, nil
}

func (s *FlowService) Create(req *models.FlowRequest, userID int) (int64, error) {
	steps := make([]models.FlowStep, 0, len(req.Steps))
	for _, sr := range req.Steps {
		steps = append(steps, models.FlowStep{
			Type:   sr.Type,
			Name:   sr.Name,
			Config: sr.Config,
		})
	}
	flow := &models.Flow{
		Name:         req.Name,
		Description:  req.Description,
		StepInterval: req.StepInterval,
		EngineID:     req.EngineID,
		UserID:       userID,
	}
	return s.repo.Create(flow, steps)
}

func (s *FlowService) Update(id int, req *models.FlowRequest) error {
	steps := make([]models.FlowStep, 0, len(req.Steps))
	for _, sr := range req.Steps {
		steps = append(steps, models.FlowStep{
			Type:   sr.Type,
			Name:   sr.Name,
			Config: sr.Config,
		})
	}
	flow := &models.Flow{
		ID:           id,
		Name:         req.Name,
		Description:  req.Description,
		StepInterval: req.StepInterval,
		EngineID:     req.EngineID,
	}
	return s.repo.Update(flow, steps)
}

func (s *FlowService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *FlowService) RunFlow(flowID int, engineID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.executors[flowID]; exists {
		return fmt.Errorf("flow %d is already running", flowID)
	}

	flow, err := s.repo.GetByID(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %v", err)
	}

	mgr := secsRunner
	status, err := mgr.GetStatus(engineID)
	if err != nil || status != "running" {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	s.executors[flowID] = time.Now()
	go mgr.ExecuteFlow(flowID, engineID, flow.Steps, func() {
		s.mu.Lock()
		delete(s.executors, flowID)
		s.mu.Unlock()
	})

	return nil
}

func (s *FlowService) StopFlow(flowID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.executors[flowID]; !exists {
		return fmt.Errorf("flow %d is not running", flowID)
	}

	mgr := secsRunner
	mgr.CancelFlow(flowID)
	delete(s.executors, flowID)
	return nil
}

func (s *FlowService) GetRunStatus(flowID int) (*models.FlowRunStatus, error) {
	s.mu.RLock()
	_, running := s.executors[flowID]
	s.mu.RUnlock()

	if !running {
		return &models.FlowRunStatus{FlowID: flowID, Status: "idle"}, nil
	}

	mgr := secsRunner
	return mgr.GetFlowStatus(flowID), nil
}
