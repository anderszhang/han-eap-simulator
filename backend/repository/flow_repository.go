package repository

import (
	"database/sql"

	"hh_eap_simualator/models"
)

type FlowRepository struct {
	db *sql.DB
}

func NewFlowRepository(db *sql.DB) *FlowRepository {
	return &FlowRepository{db: db}
}

func (r *FlowRepository) GetAll(params models.FlowQuery) ([]models.Flow, int, error) {
	query := `SELECT f.id, f.name, f.description, f.step_interval, f.comm_mode, f.published, f.constant_variables, f.user_id, u.username, f.create_time, f.update_time
		FROM flow f
		LEFT JOIN users u ON f.user_id = u.id
		WHERE 1=1`
	var args []interface{}

	if params.Name != "" {
		query += ` AND f.name LIKE ?`
		args = append(args, "%"+params.Name+"%")
	}

	if params.Published != nil {
		query += ` AND f.published = ?`
		args = append(args, *params.Published)
	}

	if params.UserID != nil && *params.UserID > 0 {
		query += ` AND f.user_id = ?`
		args = append(args, *params.UserID)
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM (" + query + ")"
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	query += ` ORDER BY f.create_time DESC LIMIT ? OFFSET ?`
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	flows := make([]models.Flow, 0)
	for rows.Next() {
		var f models.Flow
		if err := rows.Scan(&f.ID, &f.Name, &f.Description, &f.StepInterval, &f.CommMode, &f.Published, &f.ConstantVariables, &f.UserID, &f.Username, &f.CreateTime, &f.UpdateTime); err != nil {
			return nil, 0, err
		}
		flows = append(flows, f)
	}

	return flows, total, nil
}

func (r *FlowRepository) GetByID(id int, userID int) (*models.Flow, error) {
	var f models.Flow
	var err error
	if userID > 0 {
		err = r.db.QueryRow(
			`SELECT f.id, f.name, f.description, f.step_interval, f.comm_mode, f.published, f.edges, f.constant_variables, f.user_id, u.username, f.create_time, f.update_time
			FROM flow f
			LEFT JOIN users u ON f.user_id = u.id
			WHERE f.id = ? AND f.user_id = ?`, id, userID,
		).Scan(&f.ID, &f.Name, &f.Description, &f.StepInterval, &f.CommMode, &f.Published, &f.Edges, &f.ConstantVariables, &f.UserID, &f.Username, &f.CreateTime, &f.UpdateTime)
	} else {
		err = r.db.QueryRow(
			`SELECT f.id, f.name, f.description, f.step_interval, f.comm_mode, f.published, f.edges, f.constant_variables, f.user_id, u.username, f.create_time, f.update_time
			FROM flow f
			LEFT JOIN users u ON f.user_id = u.id
			WHERE f.id = ?`, id,
		).Scan(&f.ID, &f.Name, &f.Description, &f.StepInterval, &f.CommMode, &f.Published, &f.Edges, &f.ConstantVariables, &f.UserID, &f.Username, &f.CreateTime, &f.UpdateTime)
	}
	if err != nil {
		return nil, err
	}

	steps, err := r.GetSteps(id)
	if err != nil {
		return nil, err
	}
	f.Steps = steps
	return &f, nil
}

func (r *FlowRepository) Create(f *models.Flow, steps []models.FlowStep) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	result, err := tx.Exec(
		`INSERT INTO flow (name, description, step_interval, comm_mode, edges, constant_variables, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		f.Name, f.Description, f.StepInterval, f.CommMode, f.Edges, f.ConstantVariables, f.UserID,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	flowID, _ := result.LastInsertId()

	for i, s := range steps {
		configStr := s.Config
		if configStr == "" {
			configStr = "{}"
		}
		_, err = tx.Exec(
			`INSERT INTO flow_step (flow_id, step_order, type, name, config) VALUES (?, ?, ?, ?, ?)`,
			flowID, i+1, s.Type, s.Name, configStr,
		)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return flowID, nil
}

func (r *FlowRepository) Update(f *models.Flow, steps []models.FlowStep) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`UPDATE flow SET name=?, description=?, step_interval=?, comm_mode=?, edges=?, constant_variables=?, update_time=CURRENT_TIMESTAMP WHERE id=? AND user_id=?`,
		f.Name, f.Description, f.StepInterval, f.CommMode, f.Edges, f.ConstantVariables, f.ID, f.UserID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`DELETE FROM flow_step WHERE flow_id = ?`, f.ID)
	if err != nil {
		tx.Rollback()
		return err
	}

	for i, s := range steps {
		configStr := s.Config
		if configStr == "" {
			configStr = "{}"
		}
		_, err = tx.Exec(
			`INSERT INTO flow_step (flow_id, step_order, type, name, config) VALUES (?, ?, ?, ?, ?)`,
			f.ID, i+1, s.Type, s.Name, configStr,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *FlowRepository) Delete(id int, userID int) error {
	_, err := r.db.Exec(`DELETE FROM flow WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *FlowRepository) SetPublished(id int, published bool) error {
	_, err := r.db.Exec(`UPDATE flow SET published = ?, update_time = CURRENT_TIMESTAMP WHERE id = ?`, published, id)
	return err
}

func (r *FlowRepository) GetSteps(flowID int) ([]models.FlowStep, error) {
	rows, err := r.db.Query(
		`SELECT id, flow_id, step_order, type, name, config FROM flow_step WHERE flow_id = ? ORDER BY step_order`,
		flowID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	steps := make([]models.FlowStep, 0)
	for rows.Next() {
		var s models.FlowStep
		if err := rows.Scan(&s.ID, &s.FlowID, &s.Order, &s.Type, &s.Name, &s.Config); err != nil {
			return nil, err
		}
		steps = append(steps, s)
	}
	return steps, nil
}
