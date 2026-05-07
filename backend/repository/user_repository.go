package repository

import (
	"database/sql"

	"eap-simulator/models"
)

type UserRepository struct {
	*BaseRepository
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	var user models.User
	query := `
		SELECT u.id, u.username, u.password, u.role_id, r.name as role_name, u.status
		FROM users u 
		LEFT JOIN roles r ON u.role_id = r.id 
		WHERE u.username = ?`

	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.RoleID,
		&user.RoleName,
		&user.Status,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	var user models.User
	query := `
		SELECT u.id, u.username, u.password, u.role_id, r.name as role_name, u.status
		FROM users u 
		LEFT JOIN roles r ON u.role_id = r.id 
		WHERE u.id = ?`

	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.RoleID,
		&user.RoleName,
		&user.Status,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) UpdatePassword(id int, password string) error {
	_, err := r.db.Exec("UPDATE users SET password = ? WHERE id = ?", password, id)
	return err
}
