package service

import (
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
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

func (s *RoleService) CreateUser(req *models.CreateUserRequest) (int64, error) {
	exists, _ := s.roleRepo.UserExists(req.Username)
	if exists {
		return 0, errors.New("username already exists")
	}
	return s.roleRepo.CreateUser(req.Username, req.Password, req.RoleID)
}

func (s *RoleService) DeleteUser(id int) error {
	return s.roleRepo.DeleteUser(id)
}

func (s *RoleService) UpdateUserStatus(id int, status string) error {
	return s.roleRepo.UpdateUserStatus(id, status)
}

func (s *RoleService) ResetPassword(id int, password string) error {
	return s.roleRepo.UpdateUserPassword(id, password)
}

func (s *RoleService) GetUserByID(id int) (*models.User, error) {
	return s.roleRepo.GetUserByID(id)
}
