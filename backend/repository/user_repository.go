package repository

import (
	"database/sql"

	"hh_eap_simualator/models"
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

func (r *UserRepository) IsAdminSetupPending() (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE id = 1
		  AND username = 'bootstrap_admin'
		  AND password = ''
		  AND status = 'disabled'
	`).Scan(&count)
	return count == 1, err
}

func (r *UserRepository) SetupInitialAdmin(username, password string) error {
	result, err := r.db.Exec(`
		UPDATE users
		SET username = ?, password = ?, status = 'enabled'
		WHERE id = 1
		  AND username = 'bootstrap_admin'
		  AND password = ''
		  AND status = 'disabled'
	`, username, password)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *UserRepository) CreateUser(username, password string, roleID int) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO users (username, password, role_id, status) VALUES (?, ?, ?, 'enabled')",
		username, password, roleID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
