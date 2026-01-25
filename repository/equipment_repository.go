package repository

import (
	"database/sql"
	"errors"

	"eap-simulator/models"
)

type EquipmentRepository struct {
	*BaseRepository
}

func NewEquipmentRepository(db *sql.DB) *EquipmentRepository {
	return &EquipmentRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *EquipmentRepository) GetAll(userID int, params models.EquipmentQuery) ([]models.Equipment, int, error) {
	whereClause := "WHERE e.user_id IN (SELECT id FROM users WHERE role_id = ?)"
	args := []interface{}{userID}
	argCount := 1

	if params.Mode != "" {
		argCount++
		whereClause += " AND e.mode = ?"
		args = append(args, params.Mode)
	}

	if params.EqpName != "" {
		argCount++
		whereClause += " AND e.eqp_name LIKE ?"
		args = append(args, "%"+params.EqpName+"%")
	}

	if params.IP != "" {
		argCount++
		whereClause += " AND e.ip LIKE ?"
		args = append(args, "%"+params.IP+"%")
	}

	if params.DeviceID != nil {
		argCount++
		whereClause += " AND e.device_id = ?"
		args = append(args, *params.DeviceID)
	}

	countQuery := "SELECT COUNT(*) FROM equipment e " + whereClause
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize

	dataQuery := `
		SELECT e.id, e.mode, e.eqp_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time
		FROM equipment e
		LEFT JOIN users u ON e.user_id = u.id
		` + whereClause + `
		ORDER BY e.create_time DESC
		LIMIT ? OFFSET ?`

	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var equipments []models.Equipment
	for rows.Next() {
		var e models.Equipment
		err := rows.Scan(&e.ID, &e.Mode, &e.EqpName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)
		if err != nil {
			return nil, 0, err
		}
		equipments = append(equipments, e)
	}

	return equipments, total, nil
}

func (r *EquipmentRepository) GetByID(id, userID int) (*models.Equipment, error) {
	var e models.Equipment
	query := `
		SELECT e.id, e.mode, e.eqp_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time
		FROM equipment e
		LEFT JOIN users u ON e.user_id = u.id
		WHERE e.id = ? AND e.user_id IN (SELECT id FROM users WHERE role_id = ?)`

	err := r.db.QueryRow(query, id, userID).Scan(&e.ID, &e.Mode, &e.EqpName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &e, nil
}

func (r *EquipmentRepository) Create(equipment *models.Equipment) (int64, error) {
	query := `
		INSERT INTO equipment (mode, eqp_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.db.Exec(query, equipment.Mode, equipment.EqpName, equipment.IP, equipment.Port, equipment.T3, equipment.T5, equipment.T6, equipment.T7, equipment.T8, equipment.DeviceID, equipment.Description, equipment.UserID, equipment.CreateTime)

	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (r *EquipmentRepository) Update(equipment *models.Equipment) error {
	query := `UPDATE equipment SET mode = ?, eqp_name = ?, ip = ?, port = ?, t3 = ?, t5 = ?, t6 = ?, t7 = ?, t8 = ?, device_id = ?, description = ? WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)`

	result, err := r.db.Exec(query, equipment.Mode, equipment.EqpName, equipment.IP, equipment.Port, equipment.T3, equipment.T5, equipment.T6, equipment.T7, equipment.T8, equipment.DeviceID, equipment.Description, equipment.ID, equipment.UserID)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("equipment not found")
	}

	return nil
}

func (r *EquipmentRepository) Delete(id, userID int) error {
	query := "DELETE FROM equipment WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)"
	result, err := r.db.Exec(query, id, userID)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("equipment not found")
	}

	return nil
}
