package service

import (
	"database/sql"
	"errors"

	"eap-simulator/models"
	"eap-simulator/repository"
)

type SMLService struct {
	smlRepo *repository.SMLRepository
}

func NewSMLService(db *sql.DB) *SMLService {
	return &SMLService{
		smlRepo: repository.NewSMLRepository(db),
	}
}

func (s *SMLService) GetTree(userID int) ([]models.SMLNode, error) {
	return s.smlRepo.GetTree(userID)
}

func (s *SMLService) GetByID(id, userID int) (*models.SMLNode, error) {
	node, err := s.smlRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("SML node not found")
		}
		return nil, err
	}
	return node, nil
}

func (s *SMLService) Create(userID int, req *models.SMLNodeRequest) (int64, error) {
	return s.smlRepo.Create(userID, req)
}

func (s *SMLService) Update(id, userID int, req *models.SMLNodeRequest) error {
	return s.smlRepo.Update(id, userID, req)
}

func (s *SMLService) Delete(id, userID int) error {
	err := s.smlRepo.Delete(id, userID)
	if err != nil && err.Error() == "cannot delete node with children" {
		return errors.New("cannot delete folder with children")
	}
	return err
}

func (s *SMLService) CountChildren(id int) (int, error) {
	return s.smlRepo.CountChildren(id)
}
