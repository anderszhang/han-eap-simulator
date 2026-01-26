package repository

import (
	"database/sql"
	"errors"

	"eap-simulator/models"
)

type EngineRepository struct {
	*BaseRepository
}

func NewEngineRepository(db *sql.DB) *EngineRepository {
	return &EngineRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *EngineRepository) GetAll(userID int, params models.EngineQuery) ([]models.Engine, int, error) {
	whereClause := "WHERE e.user_id IN (SELECT id FROM users WHERE role_id = ?)"
	args := []interface{}{userID}
	argCount := 1

	if params.Mode != "" {
		argCount++
		whereClause += " AND e.mode = ?"
		args = append(args, params.Mode)
	}

	if params.EngineName != "" {
		argCount++
		whereClause += " AND e.engine_name LIKE ?"
		args = append(args, "%"+params.EngineName+"%")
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

	countQuery := "SELECT COUNT(*) FROM engine e " + whereClause
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize

	dataQuery := `
		SELECT e.id, e.mode, e.engine_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time
		FROM engine e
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

	var engines []models.Engine
	for rows.Next() {
		var e models.Engine
		err := rows.Scan(&e.ID, &e.Mode, &e.EngineName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)
		if err != nil {
			return nil, 0, err
		}
		engines = append(engines, e)
	}

	return engines, total, nil
}

func (r *EngineRepository) GetByID(id, userID int) (*models.Engine, error) {
	var e models.Engine
	query := `
		SELECT e.id, e.mode, e.engine_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time
		FROM engine e
		LEFT JOIN users u ON e.user_id = u.id
		WHERE e.id = ? AND e.user_id IN (SELECT id FROM users WHERE role_id = ?)`

	err := r.db.QueryRow(query, id, userID).Scan(&e.ID, &e.Mode, &e.EngineName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &e, nil
}

func (r *EngineRepository) Create(engine *models.Engine) (int64, error) {
	query := `
		INSERT INTO engine (mode, engine_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.db.Exec(query, engine.Mode, engine.EngineName, engine.IP, engine.Port, engine.T3, engine.T5, engine.T6, engine.T7, engine.T8, engine.DeviceID, engine.Description, engine.UserID, engine.CreateTime)

	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (r *EngineRepository) Update(engine *models.Engine) error {
	query := `UPDATE engine SET mode = ?, engine_name = ?, ip = ?, port = ?, t3 = ?, t5 = ?, t6 = ?, t7 = ?, t8 = ?, device_id = ?, description = ? WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)`

	result, err := r.db.Exec(query, engine.Mode, engine.EngineName, engine.IP, engine.Port, engine.T3, engine.T5, engine.T6, engine.T7, engine.T8, engine.DeviceID, engine.Description, engine.ID, engine.UserID)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("engine not found")
	}

	return nil
}

func (r *EngineRepository) Delete(id, userID int) error {
	query := "DELETE FROM engine WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)"
	result, err := r.db.Exec(query, id, userID)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("engine not found")
	}

	return nil
}
