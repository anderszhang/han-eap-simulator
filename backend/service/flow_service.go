package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type SecsRunner interface {
	GetStatus(engineID int) (string, error)
	ExecuteFlow(flowID int, engineID int, steps []models.FlowStep, stepInterval int, edgesJSON string, startIdx int, initialVariables map[string]string, onDone func())
	CancelFlow(flowID int)
	GetFlowStatus(flowID int) *models.FlowRunStatus
}

var secsRunner SecsRunner
var ErrInvalidStartStepID = errors.New("invalid startStepId")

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

func (s *FlowService) GetByID(id int, userID int) (*models.Flow, error) {
	flow, err := s.repo.GetByID(id, userID)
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
		CommMode:     req.CommMode,
		Edges:        req.Edges,
		UserID:       userID,
	}
	return s.repo.Create(flow, steps)
}

func (s *FlowService) Update(id int, req *models.FlowRequest, userID int) error {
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
		CommMode:     req.CommMode,
		Edges:        req.Edges,
		UserID:       userID,
	}
	return s.repo.Update(flow, steps)
}

func (s *FlowService) Delete(id int, userID int) error {
	return s.repo.Delete(id, userID)
}

func (s *FlowService) RunFlow(flowID int, engineID int, startStepID string, initialVariables map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.executors[flowID]; exists {
		return fmt.Errorf("flow %d is already running", flowID)
	}

	flow, err := s.repo.GetByID(flowID, 0)
	if err != nil {
		return fmt.Errorf("flow not found: %v", err)
	}

	startIdx, err := parseStartStepIndex(startStepID, len(flow.Steps))
	if err != nil {
		return err
	}

	mgr := secsRunner
	status, err := mgr.GetStatus(engineID)
	if err != nil || (status != "running" && status != "connected") {
		return fmt.Errorf("engine %d is not running", engineID)
	}

	s.executors[flowID] = time.Now()
	go mgr.ExecuteFlow(flowID, engineID, flow.Steps, flow.StepInterval, flow.Edges, startIdx, initialVariables, func() {
		s.mu.Lock()
		delete(s.executors, flowID)
		s.mu.Unlock()
	})

	return nil
}

func parseStartStepIndex(startStepID string, stepCount int) (int, error) {
	if startStepID == "" {
		return 0, nil
	}
	if !strings.HasPrefix(startStepID, "step_") {
		return 0, ErrInvalidStartStepID
	}
	n, err := strconv.Atoi(strings.TrimPrefix(startStepID, "step_"))
	if err != nil || n < 1 || n > stepCount {
		return 0, ErrInvalidStartStepID
	}
	return n - 1, nil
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

func (s *FlowService) Publish(flowID int) error {
	flow, err := s.repo.GetByID(flowID, 0)
	if err != nil {
		return fmt.Errorf("flow not found: %v", err)
	}

	if len(flow.Steps) == 0 {
		return fmt.Errorf("flow has no steps")
	}

	// Validate all Send steps have SML content
	for i, step := range flow.Steps {
		if step.Type == "send" {
			var cfg struct {
				Sml string `json:"sml"`
			}
			if err := json.Unmarshal([]byte(step.Config), &cfg); err != nil {
				return fmt.Errorf("step %d (%s): invalid config", i+1, step.Name)
			}
			if strings.TrimSpace(cfg.Sml) == "" {
				return fmt.Errorf("step %d (%s): Send step has no SML content", i+1, step.Name)
			}
		}
	}

	// Validate all nodes are reachable from the first step
	if err := validateReachability(flow.Steps); err != nil {
		return err
	}

	return s.repo.SetPublished(flowID, true)
}

func (s *FlowService) Unpublish(flowID int) error {
	return s.repo.SetPublished(flowID, false)
}

func validateReachability(steps []models.FlowStep) error {
	if len(steps) == 0 {
		return nil
	}

	visited := make([]bool, len(steps))
	var dfs func(idx int)
	dfs = func(idx int) {
		if idx < 0 || idx >= len(steps) || visited[idx] {
			return
		}
		visited[idx] = true

		step := steps[idx]
		var cfg struct {
			Rules []struct {
				TargetStepIdx int `json:"targetStepIdx"`
			} `json:"rules"`
			DefaultStepIdx *int `json:"defaultStepIdx"`
		}
		json.Unmarshal([]byte(step.Config), &cfg)

		for _, rule := range cfg.Rules {
			dfs(rule.TargetStepIdx)
		}
		if cfg.DefaultStepIdx != nil {
			dfs(*cfg.DefaultStepIdx)
		}

		// Sequential: next step is reachable
		dfs(idx + 1)
	}

	dfs(0)

	var unreachable []string
	for i, v := range visited {
		if !v {
			unreachable = append(unreachable, fmt.Sprintf("#%d %s", i+1, steps[i].Name))
		}
	}

	if len(unreachable) > 0 {
		return fmt.Errorf("unreachable steps: %s", strings.Join(unreachable, ", "))
	}
	return nil
}
