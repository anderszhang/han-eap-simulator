package service

import (
	"database/sql"
	"errors"
	"strings"

	"hh_eap_simualator/config"
	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
	"hh_eap_simualator/utils"
)

type UserService struct {
	userRepo *repository.UserRepository
	authCfg  config.AuthConfig
}

func NewUserService(db *sql.DB, authCfg ...config.AuthConfig) *UserService {
	cfg := config.AuthConfig{}
	if len(authCfg) > 0 {
		cfg = authCfg[0]
	}
	return &UserService{
		userRepo: repository.NewUserRepository(db),
		authCfg:  cfg,
	}
}

func (s *UserService) Login(username, password string) (*models.User, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if user.Status == "disabled" {
		return nil, errors.New("account disabled")
	}

	if !utils.VerifyPassword(user.Password, password) {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *UserService) PasswordChangeRequired(user *models.User, loginPassword string) bool {
	if user == nil || user.RoleID != 1 {
		return false
	}
	if !strings.EqualFold(user.Username, s.authCfg.InitialAdminUsername) && !strings.EqualFold(user.Username, "admin") {
		return false
	}
	initialPassword := strings.TrimSpace(s.authCfg.InitialAdminPassword)
	return initialPassword != "" && loginPassword == initialPassword
}

func (s *UserService) ChangePassword(userID int, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if !utils.VerifyPassword(user.Password, oldPassword) {
		return errors.New("incorrect old password")
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(userID, hash)
}

func (s *UserService) Register(username, password string) (*models.User, error) {
	_, err := s.userRepo.GetByUsername(username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	id, err := s.userRepo.CreateUser(username, hash, 2)
	if err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(int(id))
}
