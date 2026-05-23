package repository

import (
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
)

type AutoReplyRepository struct {
	*BaseRepository
}

func NewAutoReplyRepository(db *sql.DB) *AutoReplyRepository {
	return &AutoReplyRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *AutoReplyRepository) GetAll(params models.AutoReplyQuery) ([]models.AutoReply, int, error) {
	whereClause := "WHERE 1=1"
	args := []interface{}{}

	if params.SxFy != "" {
		whereClause += " AND a.sx_fy LIKE ?"
		args = append(args, "%"+params.SxFy+"%")
	}
	if params.EngineID != nil {
		whereClause += " AND a.engine_id = ?"
		args = append(args, *params.EngineID)
	}
	if params.Username != "" {
		whereClause += " AND u.username LIKE ?"
		args = append(args, "%"+params.Username+"%")
	}
	if params.UserID != nil && *params.UserID > 0 {
		whereClause += " AND a.user_id = ?"
		args = append(args, *params.UserID)
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM auto_reply a LEFT JOIN users u ON a.user_id = u.id " + whereClause
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	dataQuery := `
		SELECT a.id, a.sx_fy, a.match, a.engine_id, COALESCE(e.engine_name,''), a.variables, a.sml_id, COALESCE(s.name,''),
		       a.reply, a.user_id, COALESCE(u.username,''), a.create_time, a.update_time
		FROM auto_reply a
		LEFT JOIN users u ON a.user_id = u.id
		LEFT JOIN engine e ON a.engine_id = e.id
		LEFT JOIN sml_nodes s ON a.sml_id = s.id
		` + whereClause + `
		ORDER BY a.create_time DESC
		LIMIT ? OFFSET ?`
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.AutoReply
	for rows.Next() {
		var item models.AutoReply
		if err := rows.Scan(&item.ID, &item.SxFy, &item.Match, &item.EngineID, &item.EngineName,
			&item.Variables, &item.SmlID, &item.SmlName,
			&item.Reply, &item.UserID, &item.Username, &item.CreateTime, &item.UpdateTime); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *AutoReplyRepository) GetByID(id int, userID int) (*models.AutoReply, error) {
	var item models.AutoReply
	query := `
		SELECT a.id, a.sx_fy, a.match, a.engine_id, COALESCE(e.engine_name,''), a.variables, a.sml_id, COALESCE(s.name,''),
		       a.reply, a.user_id, COALESCE(u.username,''), a.create_time, a.update_time
		FROM auto_reply a
		LEFT JOIN users u ON a.user_id = u.id
		LEFT JOIN engine e ON a.engine_id = e.id
		LEFT JOIN sml_nodes s ON a.sml_id = s.id
		WHERE a.id = ? AND a.user_id = ?`
	err := r.db.QueryRow(query, id, userID).Scan(&item.ID, &item.SxFy, &item.Match, &item.EngineID, &item.EngineName,
		&item.Variables, &item.SmlID, &item.SmlName,
		&item.Reply, &item.UserID, &item.Username, &item.CreateTime, &item.UpdateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &item, nil
}

func (r *AutoReplyRepository) Create(item *models.AutoReply) (int64, error) {
	query := `INSERT INTO auto_reply (sx_fy, match, engine_id, variables, sml_id, reply, user_id, create_time, update_time)
	          VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`
	result, err := r.db.Exec(query, item.SxFy, item.Match, item.EngineID, item.Variables, item.SmlID, item.Reply, item.UserID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *AutoReplyRepository) Update(item *models.AutoReply) error {
	query := `UPDATE auto_reply SET sx_fy=?, match=?, engine_id=?, variables=?, sml_id=?, reply=?, update_time=CURRENT_TIMESTAMP WHERE id=? AND user_id = ?`
	result, err := r.db.Exec(query, item.SxFy, item.Match, item.EngineID, item.Variables, item.SmlID, item.Reply, item.ID, item.UserID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("auto reply not found")
	}
	return nil
}

func (r *AutoReplyRepository) Delete(id int, userID int) error {
	result, err := r.db.Exec("DELETE FROM auto_reply WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("auto reply not found")
	}
	return nil
}

func (r *AutoReplyRepository) FindBySxFy(sxFy string, engineID int) ([]models.AutoReply, error) {
	query := `
		SELECT a.id, a.sx_fy, a.match, a.engine_id, COALESCE(e.engine_name,''), a.variables, a.sml_id, COALESCE(s.name,''),
		       a.reply, a.user_id, COALESCE(u.username,''), a.create_time, a.update_time
		FROM auto_reply a
		LEFT JOIN users u ON a.user_id = u.id
		LEFT JOIN engine e ON a.engine_id = e.id
		LEFT JOIN sml_nodes s ON a.sml_id = s.id
		WHERE a.sx_fy = ? AND (a.engine_id IS NULL OR a.engine_id = ?)`
	rows, err := r.db.Query(query, sxFy, engineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.AutoReply
	for rows.Next() {
		var item models.AutoReply
		if err := rows.Scan(&item.ID, &item.SxFy, &item.Match, &item.EngineID, &item.EngineName,
			&item.Variables, &item.SmlID, &item.SmlName,
			&item.Reply, &item.UserID, &item.Username, &item.CreateTime, &item.UpdateTime); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *AutoReplyRepository) GetSmlContent(smlID int) (string, error) {
	var content string
	err := r.db.QueryRow("SELECT content FROM sml_nodes WHERE id = ? AND type = 'sml'", smlID).Scan(&content)
	if err != nil {
		return "", err
	}
	return content, nil
}
