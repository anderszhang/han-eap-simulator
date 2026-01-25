package service

import (
	"database/sql"

	"eap-simulator/models"
	"eap-simulator/repository"
)

type RoleService struct {
	roleRepo *repository.RoleRepository
}

func NewRoleService(db *sql.DB) *RoleService {
	return &RoleService{
		roleRepo: repository.NewRoleRepository(db),
	}
}

func (s *RoleService) GetAll() ([]models.Role, error) {
	return s.roleRepo.GetAll()
}

func (s *RoleService) GetUsersByRoleID(roleID int) ([]models.User, error) {
	return s.roleRepo.GetUsersByRoleID(roleID)
}

func (s *RoleService) GetAllUsers() ([]models.User, error) {
	return s.roleRepo.GetAllUsers()
}
