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
	initialPassword := strings.TrimSpace(s.authCfg.InitialAdminPassword)
	return user != nil && user.RoleID == 1 && initialPassword != "" && loginPassword == initialPassword
}

func (s *UserService) AdminSetupPending() (bool, error) {
	return s.userRepo.IsAdminSetupPending()
}

func (s *UserService) SetupInitialAdmin(password string) (*models.User, error) {
	password = strings.TrimSpace(password)
	if len(password) <= 6 {
		return nil, errors.New("admin password must be longer than 6 characters")
	}
	pending, err := s.userRepo.IsAdminSetupPending()
	if err != nil {
		return nil, err
	}
	if !pending {
		return nil, errors.New("admin setup is not available")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	if err := s.userRepo.SetupInitialAdmin("admin", hash); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("admin setup is not available")
		}
		return nil, err
	}
	return s.userRepo.GetByUsername("admin")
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
