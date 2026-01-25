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
		SELECT u.id, u.username, u.password, u.role_id, r.name as role_name 
		FROM users u 
		LEFT JOIN roles r ON u.role_id = r.id 
		WHERE u.username = ?`

	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.RoleID,
		&user.RoleName,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
