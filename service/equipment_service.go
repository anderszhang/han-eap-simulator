package service

import (
	"database/sql"
	"errors"

	"eap-simulator/models"
	"eap-simulator/repository"
)

type EquipmentService struct {
	equipmentRepo *repository.EquipmentRepository
}

func NewEquipmentService(db *sql.DB) *EquipmentService {
	return &EquipmentService{
		equipmentRepo: repository.NewEquipmentRepository(db),
	}
}

func (s *EquipmentService) GetAll(userID int, params models.EquipmentQuery) ([]models.Equipment, int, error) {
	return s.equipmentRepo.GetAll(userID, params)
}

func (s *EquipmentService) GetByID(id, userID int) (*models.Equipment, error) {
	equipment, err := s.equipmentRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("equipment not found or access denied")
		}
		return nil, err
	}
	return equipment, nil
}

func (s *EquipmentService) Create(req *models.EquipmentRequest, userID int) (int64, error) {
	if req.Mode == "active" && req.IP == "" {
		return 0, errors.New("IP address is required for active mode")
	}

	equipment := &models.Equipment{
		Mode:        req.Mode,
		EqpName:     req.EqpName,
		IP:          req.IP,
		Port:        req.Port,
		T3:          req.T3,
		T5:          req.T5,
		T6:          req.T6,
		T7:          req.T7,
		T8:          req.T8,
		DeviceID:    req.DeviceID,
		Description: req.Description,
		UserID:      userID,
		CreateTime:  "",
	}

	return s.equipmentRepo.Create(equipment)
}

func (s *EquipmentService) Update(id int, req *models.EquipmentRequest, userID int) error {
	if req.Mode == "active" && req.IP == "" {
		return errors.New("IP address is required for active mode")
	}

	existing, err := s.equipmentRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("equipment not found or access denied")
		}
		return err
	}

	existing.Mode = req.Mode
	existing.EqpName = req.EqpName
	existing.IP = req.IP
	existing.Port = req.Port
	existing.T3 = req.T3
	existing.T5 = req.T5
	existing.T6 = req.T6
	existing.T7 = req.T7
	existing.T8 = req.T8
	existing.DeviceID = req.DeviceID
	existing.Description = req.Description

	return s.equipmentRepo.Update(existing)
}

func (s *EquipmentService) Delete(id, userID int) error {
	err := s.equipmentRepo.Delete(id, userID)
	if err != nil && err.Error() == "equipment not found" {
		return errors.New("equipment not found or access denied")
	}
	return err
}
