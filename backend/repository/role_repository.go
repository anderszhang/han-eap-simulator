package repository

import (
	"database/sql"

	"hh_eap_simualator/models"
)

type RoleRepository struct {
	*BaseRepository
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *RoleRepository) GetAll() ([]models.Role, error) {
	query := `SELECT id, name, description, create_time FROM roles ORDER BY id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var r models.Role
		err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.CreateTime)
		if err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}

	return roles, nil
}

func (r *RoleRepository) GetUsersByRoleID(roleID int) ([]models.User, error) {
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name, u.status FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.role_id = ? ORDER BY u.id`
	rows, err := r.db.Query(query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName, &u.Status)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *RoleRepository) GetAllUsers() ([]models.User, error) {
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name, u.status FROM users u LEFT JOIN roles r ON u.role_id = r.id ORDER BY u.id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName, &u.Status)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *RoleRepository) CreateUser(username, password string, roleID int) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO users (username, password, role_id, status) VALUES (?, ?, ?, 'enabled')",
		username, password, roleID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *RoleRepository) DeleteUser(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *RoleRepository) UpdateUserStatus(id int, status string) error {
	_, err := r.db.Exec("UPDATE users SET status = ? WHERE id = ?", status, id)
	return err
}

func (r *RoleRepository) UpdateUserPassword(id int, password string) error {
	_, err := r.db.Exec("UPDATE users SET password = ? WHERE id = ?", password, id)
	return err
}

func (r *RoleRepository) GetUserByID(id int) (*models.User, error) {
	var u models.User
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name, u.status 
		FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.id = ?`
	err := r.db.QueryRow(query, id).Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName, &u.Status)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *RoleRepository) UserExists(username string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	return count > 0, err
}
