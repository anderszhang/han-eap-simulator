package repository

import (
	"database/sql"
	"encoding/json"

	"hh_eap_simualator/models"
)

type FlowTemplateRepository struct {
	db *sql.DB
}

func NewFlowTemplateRepository(db *sql.DB) *FlowTemplateRepository {
	return &FlowTemplateRepository{db: db}
}

func (r *FlowTemplateRepository) GetAll(params models.FlowTemplateQuery) ([]models.FlowTemplate, int, error) {
	query := `SELECT ft.id, ft.name, ft.description, ft.comm_mode, ft.step_interval, ft.user_id, u.username, ft.create_time, ft.update_time
		FROM flow_template ft
		LEFT JOIN users u ON ft.user_id = u.id
		WHERE 1=1`
	var args []interface{}

	if params.Name != "" {
		query += ` AND ft.name LIKE ?`
		args = append(args, "%"+params.Name+"%")
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM (" + query + ")"
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	query += ` ORDER BY ft.create_time DESC LIMIT ? OFFSET ?`
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	templates := make([]models.FlowTemplate, 0)
	for rows.Next() {
		var t models.FlowTemplate
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CommMode, &t.StepInterval, &t.UserID, &t.Username, &t.CreateTime, &t.UpdateTime); err != nil {
			return nil, 0, err
		}
		templates = append(templates, t)
	}

	return templates, total, nil
}

func (r *FlowTemplateRepository) GetByName(name string) (*models.FlowTemplate, error) {
	var t models.FlowTemplate
	err := r.db.QueryRow(
		`SELECT ft.id, ft.name, ft.description, ft.comm_mode, ft.step_interval, ft.edges, ft.steps, ft.user_id, u.username, ft.create_time, ft.update_time
		FROM flow_template ft
		LEFT JOIN users u ON ft.user_id = u.id
		WHERE ft.name = ?`, name,
	).Scan(&t.ID, &t.Name, &t.Description, &t.CommMode, &t.StepInterval, &t.Edges, &t.Steps, &t.UserID, &t.Username, &t.CreateTime, &t.UpdateTime)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *FlowTemplateRepository) GetByID(id int) (*models.FlowTemplate, error) {
	var t models.FlowTemplate
	err := r.db.QueryRow(
		`SELECT ft.id, ft.name, ft.description, ft.comm_mode, ft.step_interval, ft.edges, ft.steps, ft.user_id, u.username, ft.create_time, ft.update_time
		FROM flow_template ft
		LEFT JOIN users u ON ft.user_id = u.id
		WHERE ft.id = ?`, id,
	).Scan(&t.ID, &t.Name, &t.Description, &t.CommMode, &t.StepInterval, &t.Edges, &t.Steps, &t.UserID, &t.Username, &t.CreateTime, &t.UpdateTime)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *FlowTemplateRepository) Create(t *models.FlowTemplate) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO flow_template (name, description, comm_mode, step_interval, edges, steps, user_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.Name, t.Description, t.CommMode, t.StepInterval, t.Edges, t.Steps, t.UserID,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *FlowTemplateRepository) Update(t *models.FlowTemplate) error {
	_, err := r.db.Exec(
		`UPDATE flow_template SET name=?, description=?, comm_mode=?, step_interval=?, edges=?, steps=?, update_time=CURRENT_TIMESTAMP WHERE id=?`,
		t.Name, t.Description, t.CommMode, t.StepInterval, t.Edges, t.Steps, t.ID,
	)
	return err
}

func (r *FlowTemplateRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM flow_template WHERE id = ?`, id)
	return err
}

func (r *FlowTemplateRepository) StepsToJSON(steps []models.FlowStepRequest) string {
	b, _ := json.Marshal(steps)
	return string(b)
}
