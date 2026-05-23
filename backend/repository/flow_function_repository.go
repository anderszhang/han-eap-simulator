package repository

import (
	"database/sql"

	"hh_eap_simualator/models"
)

type FlowFunctionRepository struct {
	db *sql.DB
}

func NewFlowFunctionRepository(db *sql.DB) *FlowFunctionRepository {
	return &FlowFunctionRepository{db: db}
}

const flowFunctionCols = `ff.id, ff.name, ff.description, ff.params, ff.script, ff.script_js, ff.scope, ff.flow_id, ff.user_id, u.username, ff.create_time, ff.update_time`

func scanFlowFunction(scanner interface{ Scan(...interface{}) error }) (*models.FlowFunction, error) {
	var f models.FlowFunction
	if err := scanner.Scan(&f.ID, &f.Name, &f.Description, &f.Params, &f.Script, &f.ScriptJs, &f.Scope, &f.FlowID, &f.UserID, &f.Username, &f.CreateTime, &f.UpdateTime); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FlowFunctionRepository) List(flowID *int) ([]models.FlowFunction, error) {
	query := `SELECT ` + flowFunctionCols + `
		FROM flow_function ff
		LEFT JOIN users u ON ff.user_id = u.id
		WHERE 1=1`
	var args []interface{}

	if flowID != nil {
		query += ` AND (ff.scope = 'global' OR ff.flow_id = ?)`
		args = append(args, *flowID)
	}

	query += ` ORDER BY ff.scope, ff.name`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	functions := make([]models.FlowFunction, 0)
	for rows.Next() {
		f, err := scanFlowFunction(rows)
		if err != nil {
			return nil, err
		}
		functions = append(functions, *f)
	}
	return functions, nil
}

func (r *FlowFunctionRepository) GetByID(id int) (*models.FlowFunction, error) {
	return scanFlowFunction(r.db.QueryRow(
		`SELECT `+flowFunctionCols+`
		FROM flow_function ff
		LEFT JOIN users u ON ff.user_id = u.id
		WHERE ff.id = ?`, id,
	))
}

func (r *FlowFunctionRepository) Create(f *models.FlowFunction) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO flow_function (name, description, params, script, script_js, scope, flow_id, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.Name, f.Description, f.Params, f.Script, f.ScriptJs, f.Scope, f.FlowID, f.UserID,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *FlowFunctionRepository) Update(f *models.FlowFunction) error {
	_, err := r.db.Exec(
		`UPDATE flow_function SET name=?, description=?, params=?, script=?, script_js=?, scope=?, flow_id=?, update_time=CURRENT_TIMESTAMP WHERE id=?`,
		f.Name, f.Description, f.Params, f.Script, f.ScriptJs, f.Scope, f.FlowID, f.ID,
	)
	return err
}

func (r *FlowFunctionRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM flow_function WHERE id = ?`, id)
	return err
}

func (r *FlowFunctionRepository) GetByIDs(ids []int) ([]models.FlowFunction, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query := `SELECT ` + flowFunctionCols + `
		FROM flow_function ff
		LEFT JOIN users u ON ff.user_id = u.id
		WHERE ff.id IN (` + placeholders(len(ids)) + `)`

	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	functions := make([]models.FlowFunction, 0)
	for rows.Next() {
		f, err := scanFlowFunction(rows)
		if err != nil {
			return nil, err
		}
		functions = append(functions, *f)
	}
	return functions, nil
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	result := "?"
	for i := 1; i < n; i++ {
		result += ",?"
	}
	return result
}
