package service

import (
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type EngineService struct {
	engineRepo *repository.EngineRepository
}

func NewEngineService(db *sql.DB) *EngineService {
	return &EngineService{
		engineRepo: repository.NewEngineRepository(db),
	}
}

func (s *EngineService) GetAll(userID int, params models.EngineQuery) ([]models.Engine, int, error) {
	return s.engineRepo.GetAll(userID, params)
}

func (s *EngineService) GetByID(id, userID int) (*models.Engine, error) {
	engine, err := s.engineRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("engine not found or access denied")
		}
		return nil, err
	}
	return engine, nil
}

func (s *EngineService) Create(req *models.EngineRequest, userID int) (int64, error) {
	if req.Mode == "active" && req.IP == "" {
		return 0, errors.New("IP address is required for active mode")
	}

	engine := &models.Engine{
		Mode:        req.Mode,
		EngineName:  req.EngineName,
		IP:          req.IP,
		Port:        req.Port,
		T3:          req.T3,
		T5:          req.T5,
		T6:          req.T6,
		T7:          req.T7,
		T8:          req.T8,
		DeviceID:    req.DeviceID,
		Description: req.Description,
		ChecklistID: req.ChecklistID,
		UserID:      userID,
		CreateTime:  "",
	}

	return s.engineRepo.Create(engine)
}

func (s *EngineService) Update(id int, req *models.EngineRequest, userID int) error {
	if req.Mode == "active" && req.IP == "" {
		return errors.New("IP address is required for active mode")
	}

	existing, err := s.engineRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("engine not found or access denied")
		}
		return err
	}

	existing.Mode = req.Mode
	existing.EngineName = req.EngineName
	existing.IP = req.IP
	existing.Port = req.Port
	existing.T3 = req.T3
	existing.T5 = req.T5
	existing.T6 = req.T6
	existing.T7 = req.T7
	existing.T8 = req.T8
	existing.DeviceID = req.DeviceID
	existing.Description = req.Description
	existing.ChecklistID = req.ChecklistID
	existing.UserID = userID

	return s.engineRepo.Update(existing)
}

func (s *EngineService) Delete(id, userID int) error {
	err := s.engineRepo.Delete(id, userID)
	if err != nil && err.Error() == "engine not found" {
		return errors.New("engine not found or access denied")
	}
	return err
}
