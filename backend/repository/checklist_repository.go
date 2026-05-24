package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"hh_eap_simualator/models"
)

type ChecklistRepository struct {
	*BaseRepository
}

func NewChecklistRepository(db *sql.DB) *ChecklistRepository {
	return &ChecklistRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *ChecklistRepository) GetAllNames() ([]models.Checklist, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.name, c.vendor_id, COALESCE(v.name, c.vendor, '') AS vendor, c.model
		FROM checklists c
		LEFT JOIN vendors v ON v.id = c.vendor_id
		ORDER BY c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.Checklist
	for rows.Next() {
		var c models.Checklist
		var vendorID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Name, &vendorID, &c.Vendor, &c.Model); err != nil {
			return nil, err
		}
		c.VendorID = nullableIntPtr(vendorID)
		items = append(items, c)
	}
	return items, nil
}

func (r *ChecklistRepository) GetAll(params models.ChecklistQuery) ([]models.Checklist, int, error) {
	whereClause := "WHERE 1=1"
	var args []interface{}

	if params.Name != "" {
		whereClause += " AND c.name LIKE ?"
		args = append(args, "%"+params.Name+"%")
	}
	if params.Vendor != "" {
		whereClause += " AND COALESCE(v.name, c.vendor, '') LIKE ?"
		args = append(args, "%"+params.Vendor+"%")
	}
	if params.Model != "" {
		whereClause += " AND c.model LIKE ?"
		args = append(args, "%"+params.Model+"%")
	}
	if params.EngineID != nil {
		whereClause += " AND EXISTS (SELECT 1 FROM checklist_engines ce WHERE ce.checklist_id = c.id AND ce.engine_id = ?)"
		args = append(args, *params.EngineID)
	}
	if params.UserID != nil && *params.UserID > 0 {
		whereClause += " AND c.user_id = ?"
		args = append(args, *params.UserID)
	}

	countQuery := "SELECT COUNT(*) FROM checklists c LEFT JOIN vendors v ON v.id = c.vendor_id " + whereClause
	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	offset := (params.Page - 1) * params.PageSize

	dataQuery := fmt.Sprintf(`
		SELECT c.id, c.name, c.vendor_id, COALESCE(v.name, c.vendor, '') AS vendor, c.model, c.description, c.user_id, u.username,
		       c.create_time, c.update_time,
		       COALESCE(c.data_id_type, 'U2') AS data_id_type,
		       COALESCE(c.vid_type, 'U4') AS vid_type,
		       COALESCE(c.rptid_type, 'U4') AS rptid_type,
		       COALESCE(c.ceid_type, 'U4') AS ceid_type,
		       COALESCE(c.ecid_type, 'U4') AS ecid_type,
		       COALESCE(c.alid_type, 'U4') AS alid_type,
		       COALESCE(c.rsdc_type, 'U12') AS rsdc_type,
		       COALESCE((
		           SELECT em.description
		           FROM equipment_models em
		           JOIN vendors ev ON ev.id = em.vendor_id
		           WHERE em.name = c.model
		             AND ((c.vendor_id IS NOT NULL AND em.vendor_id = c.vendor_id)
		                  OR (c.vendor_id IS NULL AND ev.name = c.vendor))
		           ORDER BY CASE WHEN em.description IS NULL OR em.description = '' THEN 1 ELSE 0 END,
		                    em.update_time DESC,
		                    em.id DESC
		           LIMIT 1
		       ), '') AS model_desc
		FROM checklists c
		LEFT JOIN vendors v ON v.id = c.vendor_id
		LEFT JOIN users u ON c.user_id = u.id
		%s
		ORDER BY c.create_time DESC
		LIMIT ? OFFSET ?`, whereClause)
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var checklists []models.Checklist
	for rows.Next() {
		var c models.Checklist
		var vendorID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Name, &vendorID, &c.Vendor, &c.Model, &c.Description,
			&c.UserID, &c.Username, &c.CreateTime, &c.UpdateTime, &c.DATAIDType, &c.VIDType, &c.RPTIDType, &c.CEIDType, &c.ECIDType, &c.ALIDType, &c.RSDCType, &c.ModelDesc); err != nil {
			return nil, 0, err
		}
		c.VendorID = nullableIntPtr(vendorID)
		checklists = append(checklists, c)
	}

	for i := range checklists {
		r.fillChecklistStats(&checklists[i])
	}

	return checklists, total, nil
}

func (r *ChecklistRepository) fillChecklistStats(c *models.Checklist) {
	r.db.QueryRow("SELECT COUNT(*) FROM checklist_vids WHERE checklist_id = ?", c.ID).Scan(&c.VIDCount)
	r.db.QueryRow("SELECT COUNT(*) FROM checklist_ceids WHERE checklist_id = ?", c.ID).Scan(&c.CEIDCount)

	rows, err := r.db.Query(`
		SELECT e.id, e.engine_name
		FROM checklist_engines ce
		JOIN engine e ON ce.engine_id = e.id
		WHERE ce.checklist_id = ?`, c.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id int
			var name string
			if rows.Scan(&id, &name) == nil {
				c.EngineIDs = append(c.EngineIDs, id)
				c.Engines = append(c.Engines, name)
			}
		}
	}
}

func (r *ChecklistRepository) GetByID(id int, userID int) (*models.Checklist, error) {
	var c models.Checklist
	query := `SELECT c.id, c.name, c.vendor_id, COALESCE(v.name, c.vendor, '') AS vendor, c.model, c.description, c.user_id, u.username,
	          c.create_time, c.update_time,
	          COALESCE(c.data_id_type, 'U2') AS data_id_type,
	          COALESCE(c.vid_type, 'U4') AS vid_type,
	          COALESCE(c.rptid_type, 'U4') AS rptid_type,
	          COALESCE(c.ceid_type, 'U4') AS ceid_type,
	          COALESCE(c.ecid_type, 'U4') AS ecid_type,
	          COALESCE(c.alid_type, 'U4') AS alid_type,
	          COALESCE(c.rsdc_type, 'U12') AS rsdc_type,
	          COALESCE((
	              SELECT em.description
	              FROM equipment_models em
	              JOIN vendors ev ON ev.id = em.vendor_id
	              WHERE em.name = c.model
	                AND ((c.vendor_id IS NOT NULL AND em.vendor_id = c.vendor_id)
	                     OR (c.vendor_id IS NULL AND ev.name = c.vendor))
	              ORDER BY CASE WHEN em.description IS NULL OR em.description = '' THEN 1 ELSE 0 END,
	                       em.update_time DESC,
	                       em.id DESC
	              LIMIT 1
	          ), '') AS model_desc
	          FROM checklists c
	          LEFT JOIN vendors v ON v.id = c.vendor_id
	          LEFT JOIN users u ON c.user_id = u.id
	          WHERE c.id = ?`
	args := []interface{}{id}
	if userID > 0 {
		query += " AND c.user_id = ?"
		args = append(args, userID)
	}

	var vendorID sql.NullInt64
	err := r.db.QueryRow(query, args...).Scan(&c.ID, &c.Name, &vendorID, &c.Vendor, &c.Model, &c.Description,
		&c.UserID, &c.Username, &c.CreateTime, &c.UpdateTime, &c.DATAIDType, &c.VIDType, &c.RPTIDType, &c.CEIDType, &c.ECIDType, &c.ALIDType, &c.RSDCType, &c.ModelDesc)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	c.VendorID = nullableIntPtr(vendorID)
	r.fillChecklistStats(&c)
	return &c, nil
}

func (r *ChecklistRepository) Create(c *models.Checklist) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO checklists (name, vendor_id, vendor, model, description, data_id_type, vid_type, rptid_type, ceid_type, ecid_type, alid_type, rsdc_type, user_id, create_time, update_time)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		c.Name, nullableIntArg(c.VendorID), c.Vendor, c.Model, c.Description, c.DATAIDType, c.VIDType, c.RPTIDType, c.CEIDType, c.ECIDType, c.ALIDType, c.RSDCType, c.UserID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) Update(c *models.Checklist) error {
	result, err := r.db.Exec(
		`UPDATE checklists SET name=?, vendor_id=?, vendor=?, model=?, description=?, data_id_type=?, vid_type=?, rptid_type=?, ceid_type=?, ecid_type=?, alid_type=?, rsdc_type=?, update_time=CURRENT_TIMESTAMP WHERE id=? AND user_id = ?`,
		c.Name, nullableIntArg(c.VendorID), c.Vendor, c.Model, c.Description, c.DATAIDType, c.VIDType, c.RPTIDType, c.CEIDType, c.ECIDType, c.ALIDType, c.RSDCType, c.ID, c.UserID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("checklist not found")
	}
	return nil
}

func (r *ChecklistRepository) Delete(id int, userID int) error {
	result, err := r.db.Exec("DELETE FROM checklists WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("checklist not found")
	}
	return nil
}

func (r *ChecklistRepository) SetEngines(checklistID int, engineIDs []int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM checklist_engines WHERE checklist_id = ?", checklistID); err != nil {
		return err
	}
	for _, eid := range engineIDs {
		if _, err := tx.Exec("INSERT INTO checklist_engines (checklist_id, engine_id) VALUES (?, ?)", checklistID, eid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *ChecklistRepository) GetEngines(checklistID int) ([]int, error) {
	rows, err := r.db.Query("SELECT engine_id FROM checklist_engines WHERE checklist_id = ?", checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// --- VID CRUD ---

func (r *ChecklistRepository) GetVIDs(checklistID int) ([]models.ChecklistVID, error) {
	rows, err := r.db.Query(
		`SELECT id, checklist_id, vid, name, value, format, require, description, sort_order
		 FROM checklist_vids WHERE checklist_id = ? ORDER BY sort_order, id`, checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.ChecklistVID
	for rows.Next() {
		var v models.ChecklistVID
		if err := rows.Scan(&v.ID, &v.ChecklistID, &v.VID, &v.Name, &v.Value, &v.Format, &v.Require, &v.Description, &v.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, nil
}

func (r *ChecklistRepository) VIDExistsByField(checklistID int, field string, value interface{}, excludeID int) (bool, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM checklist_vids WHERE checklist_id=? AND %s=? AND id!=?", field)
	var count int
	err := r.db.QueryRow(query, checklistID, value, excludeID).Scan(&count)
	return count > 0, err
}

func (r *ChecklistRepository) RPTIDExistsByField(checklistID int, field string, value interface{}, excludeID int) (bool, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM checklist_rptids WHERE checklist_id=? AND %s=? AND id!=?", field)
	var count int
	err := r.db.QueryRow(query, checklistID, value, excludeID).Scan(&count)
	return count > 0, err
}

func (r *ChecklistRepository) CreateVID(v *models.ChecklistVID) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO checklist_vids (checklist_id, vid, name, value, format, require, description, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ChecklistID, v.VID, v.Name, v.Value, v.Format, v.Require, v.Description, v.SortOrder)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) UpdateVID(v *models.ChecklistVID) error {
	result, err := r.db.Exec(
		`UPDATE checklist_vids SET vid=?, name=?, value=?, format=?, require=?, description=?, sort_order=? WHERE id=? AND checklist_id=?`,
		v.VID, v.Name, v.Value, v.Format, v.Require, v.Description, v.SortOrder, v.ID, v.ChecklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("VID not found")
	}
	return nil
}

func (r *ChecklistRepository) DeleteVID(id, checklistID int) error {
	result, err := r.db.Exec("DELETE FROM checklist_vids WHERE id=? AND checklist_id=?", id, checklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("VID not found")
	}
	return nil
}

func (r *ChecklistRepository) BatchCreateVIDs(items []models.ChecklistVID) error {
	if len(items) == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("INSERT INTO checklist_vids (checklist_id, vid, name, value, format, require, description, sort_order) VALUES ")
	var args []interface{}
	for i, v := range items {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("(?,?,?,?,?,?,?,?)")
		args = append(args, v.ChecklistID, v.VID, v.Name, v.Value, v.Format, v.Require, v.Description, v.SortOrder)
	}
	_, err := r.db.Exec(sb.String(), args...)
	return err
}

// --- RPTID CRUD ---

func (r *ChecklistRepository) GetRPTIDs(checklistID int) ([]models.ChecklistRPTID, error) {
	rows, err := r.db.Query(
		`SELECT id, checklist_id, rptid, name, links, require, description, sort_order
		 FROM checklist_rptids WHERE checklist_id = ? ORDER BY sort_order, id`, checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.ChecklistRPTID
	for rows.Next() {
		var v models.ChecklistRPTID
		if err := rows.Scan(&v.ID, &v.ChecklistID, &v.RPTID, &v.Name, &v.Links, &v.Require, &v.Description, &v.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, nil
}

func (r *ChecklistRepository) CreateRPTID(v *models.ChecklistRPTID) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO checklist_rptids (checklist_id, rptid, name, links, require, description, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ChecklistID, v.RPTID, v.Name, v.Links, v.Require, v.Description, v.SortOrder)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) UpdateRPTID(v *models.ChecklistRPTID) error {
	result, err := r.db.Exec(
		`UPDATE checklist_rptids SET rptid=?, name=?, links=?, require=?, description=?, sort_order=? WHERE id=? AND checklist_id=?`,
		v.RPTID, v.Name, v.Links, v.Require, v.Description, v.SortOrder, v.ID, v.ChecklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("RPTID not found")
	}
	return nil
}

func (r *ChecklistRepository) DeleteRPTID(id, checklistID int) error {
	result, err := r.db.Exec("DELETE FROM checklist_rptids WHERE id=? AND checklist_id=?", id, checklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("RPTID not found")
	}
	return nil
}

func (r *ChecklistRepository) BatchCreateRPTIDs(items []models.ChecklistRPTID) error {
	if len(items) == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("INSERT INTO checklist_rptids (checklist_id, rptid, name, links, require, description, sort_order) VALUES ")
	var args []interface{}
	for i, v := range items {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("(?,?,?,?,?,?,?)")
		args = append(args, v.ChecklistID, v.RPTID, v.Name, v.Links, v.Require, v.Description, v.SortOrder)
	}
	_, err := r.db.Exec(sb.String(), args...)
	return err
}

// --- CEID CRUD ---

func (r *ChecklistRepository) GetCEIDs(checklistID int) ([]models.ChecklistCEID, error) {
	rows, err := r.db.Query(
		`SELECT id, checklist_id, ceid, name, links, handler, require, description, sort_order
		 FROM checklist_ceids WHERE checklist_id = ? ORDER BY sort_order, id`, checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.ChecklistCEID
	for rows.Next() {
		var v models.ChecklistCEID
		if err := rows.Scan(&v.ID, &v.ChecklistID, &v.CEID, &v.Name, &v.Links, &v.Handler, &v.Require, &v.Description, &v.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, nil
}

func (r *ChecklistRepository) CreateCEID(v *models.ChecklistCEID) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO checklist_ceids (checklist_id, ceid, name, links, handler, require, description, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ChecklistID, v.CEID, v.Name, v.Links, v.Handler, v.Require, v.Description, v.SortOrder)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) UpdateCEID(v *models.ChecklistCEID) error {
	result, err := r.db.Exec(
		`UPDATE checklist_ceids SET ceid=?, name=?, links=?, handler=?, require=?, description=?, sort_order=? WHERE id=? AND checklist_id=?`,
		v.CEID, v.Name, v.Links, v.Handler, v.Require, v.Description, v.SortOrder, v.ID, v.ChecklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("CEID not found")
	}
	return nil
}

func (r *ChecklistRepository) DeleteCEID(id, checklistID int) error {
	result, err := r.db.Exec("DELETE FROM checklist_ceids WHERE id=? AND checklist_id=?", id, checklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("CEID not found")
	}
	return nil
}

func (r *ChecklistRepository) BatchCreateCEIDs(items []models.ChecklistCEID) error {
	if len(items) == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("INSERT INTO checklist_ceids (checklist_id, ceid, name, links, handler, require, description, sort_order) VALUES ")
	var args []interface{}
	for i, v := range items {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("(?,?,?,?,?,?,?,?)")
		args = append(args, v.ChecklistID, v.CEID, v.Name, v.Links, v.Handler, v.Require, v.Description, v.SortOrder)
	}
	_, err := r.db.Exec(sb.String(), args...)
	return err
}

// --- ValueMap CRUD ---

func (r *ChecklistRepository) GetValueMaps(checklistID int) ([]models.ChecklistValueMap, error) {
	rows, err := r.db.Query(
		`SELECT id, checklist_id, vid_name, key, value, sort_order
		 FROM checklist_value_maps WHERE checklist_id = ? ORDER BY vid_name, sort_order, id`, checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.ChecklistValueMap
	for rows.Next() {
		var v models.ChecklistValueMap
		if err := rows.Scan(&v.ID, &v.ChecklistID, &v.VIDName, &v.Key, &v.Value, &v.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, nil
}

func (r *ChecklistRepository) CreateValueMap(v *models.ChecklistValueMap) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO checklist_value_maps (checklist_id, vid_name, key, value, sort_order)
		 VALUES (?, ?, ?, ?, ?)`,
		v.ChecklistID, v.VIDName, v.Key, v.Value, v.SortOrder)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) UpdateValueMap(v *models.ChecklistValueMap) error {
	result, err := r.db.Exec(
		`UPDATE checklist_value_maps SET vid_name=?, key=?, value=?, sort_order=? WHERE id=? AND checklist_id=?`,
		v.VIDName, v.Key, v.Value, v.SortOrder, v.ID, v.ChecklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("ValueMap not found")
	}
	return nil
}

func (r *ChecklistRepository) DeleteValueMap(id, checklistID int) error {
	result, err := r.db.Exec("DELETE FROM checklist_value_maps WHERE id=? AND checklist_id=?", id, checklistID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("ValueMap not found")
	}
	return nil
}

func (r *ChecklistRepository) BatchCreateValueMaps(items []models.ChecklistValueMap) error {
	if len(items) == 0 {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("INSERT INTO checklist_value_maps (checklist_id, vid_name, key, value, sort_order) VALUES ")
	var args []interface{}
	for i, v := range items {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("(?,?,?,?,?)")
		args = append(args, v.ChecklistID, v.VIDName, v.Key, v.Value, v.SortOrder)
	}
	_, err := r.db.Exec(sb.String(), args...)
	return err
}

func nullableIntPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	v := int(value.Int64)
	return &v
}

func nullableIntArg(value *int) interface{} {
	if value == nil {
		return nil
	}
	return *value
}
