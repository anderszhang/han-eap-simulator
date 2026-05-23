package service

import (
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(db),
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

	if user.Password != password {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *UserService) ChangePassword(userID int, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user.Password != oldPassword {
		return errors.New("incorrect old password")
	}
	return s.userRepo.UpdatePassword(userID, newPassword)
}

func (s *UserService) Register(username, password string) (*models.User, error) {
	_, err := s.userRepo.GetByUsername(username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	id, err := s.userRepo.CreateUser(username, password, 2)
	if err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(int(id))
}
