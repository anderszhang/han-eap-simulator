package repository

import (
	"database/sql"

	"eap-simulator/models"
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
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.role_id = ? ORDER BY u.id`
	rows, err := r.db.Query(query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *RoleRepository) GetAllUsers() ([]models.User, error) {
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name FROM users u LEFT JOIN roles r ON u.role_id = r.id ORDER BY u.id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}
