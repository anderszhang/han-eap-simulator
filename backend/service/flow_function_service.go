package service

import (
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
	"hh_eap_simualator/secs"
)

type FlowFunctionService struct {
	repo *repository.FlowFunctionRepository
}

func NewFlowFunctionService(db *sql.DB) *FlowFunctionService {
	return &FlowFunctionService{
		repo: repository.NewFlowFunctionRepository(db),
	}
}

func (s *FlowFunctionService) List(flowID *int) ([]models.FlowFunction, error) {
	return s.repo.List(flowID)
}

func (s *FlowFunctionService) GetByID(id int) (*models.FlowFunction, error) {
	f, err := s.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("function not found")
		}
		return nil, err
	}
	return f, nil
}

func (s *FlowFunctionService) Create(req *models.FlowFunctionRequest, userID int) (int64, error) {
	if req.Scope == "flow" && req.FlowID == nil {
		return 0, errors.New("flowId is required for flow-scoped functions")
	}

	f := &models.FlowFunction{
		Name:        req.Name,
		Description: req.Description,
		Params:      req.Params,
		Script:      req.Script,
		ScriptJs:    req.ScriptJs,
		Scope:       req.Scope,
		FlowID:      req.FlowID,
		UserID:      userID,
	}
	return s.repo.Create(f)
}

func (s *FlowFunctionService) Update(id int, req *models.FlowFunctionRequest) error {
	if req.Scope == "flow" && req.FlowID == nil {
		return errors.New("flowId is required for flow-scoped functions")
	}

	f := &models.FlowFunction{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Params:      req.Params,
		Script:      req.Script,
		ScriptJs:    req.ScriptJs,
		Scope:       req.Scope,
		FlowID:      req.FlowID,
	}
	return s.repo.Update(f)
}

func (s *FlowFunctionService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *FlowFunctionService) GetByIDs(ids []int) ([]models.FlowFunction, error) {
	return s.repo.GetByIDs(ids)
}

func (s *FlowFunctionService) Test(req *models.FlowFunctionTestRequest) (*models.FlowFunctionTestResponse, error) {
	result, logs, err := secs.RunFunctionScript(req.SampleSML, req.Vars, req.Script, req.Params)
	if err != nil {
		return &models.FlowFunctionTestResponse{
			Result: "",
			Logs:   logs,
			Error:  err.Error(),
		}, nil
	}
	return &models.FlowFunctionTestResponse{
		Result: result,
		Logs:   logs,
	}, nil
}
