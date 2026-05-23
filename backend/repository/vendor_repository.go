package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"hh_eap_simualator/models"
)

type VendorRepository struct {
	*BaseRepository
}

func NewVendorRepository(db *sql.DB) *VendorRepository {
	return &VendorRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *VendorRepository) GetAll(params models.VendorQuery) ([]models.Vendor, int, error) {
	whereClause := "WHERE 1=1"
	var args []interface{}

	if params.Name != "" {
		whereClause += " AND v.name LIKE ?"
		args = append(args, "%"+params.Name+"%")
	}
	if params.Country != "" {
		whereClause += " AND v.country LIKE ?"
		args = append(args, "%"+params.Country+"%")
	}

	countQuery := "SELECT COUNT(*) FROM vendors v " + whereClause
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
		SELECT v.id, v.name, v.english_name, v.full_name, v.country, v.website, v.description, v.user_id, u.username,
		       v.create_time, v.update_time
		FROM vendors v
		LEFT JOIN users u ON v.user_id = u.id
		%s
		ORDER BY v.create_time DESC
		LIMIT ? OFFSET ?`, whereClause)
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var vendors []models.Vendor
	for rows.Next() {
		var v models.Vendor
		if err := rows.Scan(&v.ID, &v.Name, &v.EnglishName, &v.FullName, &v.Country, &v.Website, &v.Description,
			&v.UserID, &v.Username, &v.CreateTime, &v.UpdateTime); err != nil {
			return nil, 0, err
		}
		vendors = append(vendors, v)
	}

	for i := range vendors {
		r.db.QueryRow("SELECT COUNT(*) FROM equipment_models WHERE vendor_id = ?", vendors[i].ID).Scan(&vendors[i].ModelCount)
	}

	return vendors, total, nil
}

func (r *VendorRepository) GetAllSimple() ([]models.Vendor, error) {
	rows, err := r.db.Query("SELECT id, name, english_name, full_name, country FROM vendors ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.Vendor
	for rows.Next() {
		var v models.Vendor
		if err := rows.Scan(&v.ID, &v.Name, &v.EnglishName, &v.FullName, &v.Country); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, nil
}

func (r *VendorRepository) GetByID(id int) (*models.Vendor, error) {
	var v models.Vendor
	query := `SELECT v.id, v.name, v.english_name, v.full_name, v.country, v.website, v.description, v.user_id, u.username,
	          v.create_time, v.update_time
	          FROM vendors v
	          LEFT JOIN users u ON v.user_id = u.id
	          WHERE v.id = ?`

	err := r.db.QueryRow(query, id).Scan(&v.ID, &v.Name, &v.EnglishName, &v.FullName, &v.Country, &v.Website, &v.Description,
		&v.UserID, &v.Username, &v.CreateTime, &v.UpdateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	r.db.QueryRow("SELECT COUNT(*) FROM equipment_models WHERE vendor_id = ?", v.ID).Scan(&v.ModelCount)
	return &v, nil
}

func (r *VendorRepository) Create(v *models.Vendor) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO vendors (name, english_name, full_name, country, website, description, user_id, create_time, update_time)
		 VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		v.Name, v.EnglishName, v.FullName, v.Country, v.Website, v.Description, v.UserID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *VendorRepository) Update(v *models.Vendor) error {
	result, err := r.db.Exec(
		`UPDATE vendors SET name=?, english_name=?, full_name=?, country=?, website=?, description=?, update_time=CURRENT_TIMESTAMP WHERE id=?`,
		v.Name, v.EnglishName, v.FullName, v.Country, v.Website, v.Description, v.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("vendor not found")
	}
	return nil
}

func (r *VendorRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM vendors WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("vendor not found")
	}
	return nil
}

func (r *VendorRepository) NameExists(name string, excludeID int) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM vendors WHERE name=? AND id!=?", name, excludeID).Scan(&count)
	return count > 0, err
}

func (r *VendorRepository) ModelCount(vendorID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM equipment_models WHERE vendor_id = ?", vendorID).Scan(&count)
	return count, err
}

func (r *VendorRepository) GetModelsByVendorID(vendorID int) ([]models.EquipmentModel, error) {
	rows, err := r.db.Query(`
		SELECT m.id, m.vendor_id, v.name, m.name, m.category, m.description, m.user_id, u.username,
		       m.create_time, m.update_time
		FROM equipment_models m
		LEFT JOIN vendors v ON m.vendor_id = v.id
		LEFT JOIN users u ON m.user_id = u.id
		WHERE m.vendor_id = ?
		ORDER BY m.create_time DESC`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.EquipmentModel
	for rows.Next() {
		var m models.EquipmentModel
		if err := rows.Scan(&m.ID, &m.VendorID, &m.VendorName, &m.Name, &m.Category, &m.Description,
			&m.UserID, &m.Username, &m.CreateTime, &m.UpdateTime); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, nil
}

func (r *VendorRepository) GetModelByID(id int) (*models.EquipmentModel, error) {
	var m models.EquipmentModel
	query := `SELECT m.id, m.vendor_id, v.name, m.name, m.category, m.description, m.user_id, u.username,
	          m.create_time, m.update_time
	          FROM equipment_models m
	          LEFT JOIN vendors v ON m.vendor_id = v.id
	          LEFT JOIN users u ON m.user_id = u.id
	          WHERE m.id = ?`
	err := r.db.QueryRow(query, id).Scan(&m.ID, &m.VendorID, &m.VendorName, &m.Name, &m.Category, &m.Description,
		&m.UserID, &m.Username, &m.CreateTime, &m.UpdateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &m, nil
}

func (r *VendorRepository) GetAllModels(params models.EquipmentModelQuery) ([]models.EquipmentModel, int, error) {
	whereClause := "WHERE 1=1"
	var args []interface{}

	if params.Name != "" {
		whereClause += " AND m.name LIKE ?"
		args = append(args, "%"+params.Name+"%")
	}
	if params.VendorID != nil {
		whereClause += " AND m.vendor_id = ?"
		args = append(args, *params.VendorID)
	}
	if params.Category != "" {
		whereClause += " AND m.category = ?"
		args = append(args, params.Category)
	}

	countQuery := "SELECT COUNT(*) FROM equipment_models m " + whereClause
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
		SELECT m.id, m.vendor_id, v.name, m.name, m.category, m.description, m.user_id, u.username,
		       m.create_time, m.update_time
		FROM equipment_models m
		LEFT JOIN vendors v ON m.vendor_id = v.id
		LEFT JOIN users u ON m.user_id = u.id
		%s
		ORDER BY m.create_time DESC
		LIMIT ? OFFSET ?`, whereClause)
	args = append(args, params.PageSize, offset)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.EquipmentModel
	for rows.Next() {
		var m models.EquipmentModel
		if err := rows.Scan(&m.ID, &m.VendorID, &m.VendorName, &m.Name, &m.Category, &m.Description,
			&m.UserID, &m.Username, &m.CreateTime, &m.UpdateTime); err != nil {
			return nil, 0, err
		}
		items = append(items, m)
	}
	return items, total, nil
}

func (r *VendorRepository) CreateModel(m *models.EquipmentModel) (int64, error) {
	result, err := r.db.Exec(
		`INSERT INTO equipment_models (vendor_id, name, category, description, user_id, create_time, update_time)
		 VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		m.VendorID, m.Name, m.Category, m.Description, m.UserID)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *VendorRepository) UpdateModel(m *models.EquipmentModel) error {
	result, err := r.db.Exec(
		`UPDATE equipment_models SET vendor_id=?, name=?, category=?, description=?, update_time=CURRENT_TIMESTAMP WHERE id=?`,
		m.VendorID, m.Name, m.Category, m.Description, m.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("equipment model not found")
	}
	return nil
}

func (r *VendorRepository) DeleteModel(id int) error {
	result, err := r.db.Exec("DELETE FROM equipment_models WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("equipment model not found")
	}
	return nil
}

func (r *VendorRepository) ModelNameExists(vendorID int, name string, excludeID int) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM equipment_models WHERE vendor_id=? AND name=? AND id!=?", vendorID, name, excludeID).Scan(&count)
	return count > 0, err
}

func (r *VendorRepository) GetAllModelsSimple() ([]models.EquipmentModel, error) {
	rows, err := r.db.Query(`
		SELECT m.id, m.vendor_id, v.name, m.name, m.category, m.description, m.user_id, u.username,
		       m.create_time, m.update_time
		FROM equipment_models m
		LEFT JOIN vendors v ON m.vendor_id = v.id
		LEFT JOIN users u ON m.user_id = u.id
		ORDER BY m.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.EquipmentModel
	for rows.Next() {
		var m models.EquipmentModel
		if err := rows.Scan(&m.ID, &m.VendorID, &m.VendorName, &m.Name, &m.Category, &m.Description,
			&m.UserID, &m.Username, &m.CreateTime, &m.UpdateTime); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, nil
}

func (r *VendorRepository) MergeVendors(sourceVendorID, targetVendorID int) (*models.VendorMergeResult, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	preview, plannedModels, err := r.prepareMergePlanTx(tx, sourceVendorID, targetVendorID)
	if err != nil {
		return nil, err
	}

	for _, m := range plannedModels {
		if _, err := tx.Exec(
			"UPDATE equipment_models SET vendor_id = ?, name = ?, update_time = CURRENT_TIMESTAMP WHERE id = ?",
			targetVendorID, m.nameForTarget, m.id,
		); err != nil {
			return nil, err
		}
	}

	if _, err := tx.Exec("DELETE FROM vendors WHERE id = ?", sourceVendorID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.VendorMergeResult{
		SourceVendorID: sourceVendorID,
		TargetVendorID: targetVendorID,
		MovedModels:    preview.MovedModels,
		RenamedModels:  preview.RenamedModels,
	}, nil
}

func (r *VendorRepository) PreviewMergeVendors(sourceVendorID, targetVendorID int) (*models.VendorMergePreviewResult, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	preview, _, err := r.prepareMergePlanTx(tx, sourceVendorID, targetVendorID)
	if err != nil {
		return nil, err
	}
	return preview, nil
}

type mergeModelPlan struct {
	id            int
	oldName       string
	nameForTarget string
}

func (r *VendorRepository) prepareMergePlanTx(tx *sql.Tx, sourceVendorID, targetVendorID int) (*models.VendorMergePreviewResult, []mergeModelPlan, error) {
	sourceName, err := r.findVendorNameTx(tx, sourceVendorID, "source")
	if err != nil {
		return nil, nil, err
	}
	targetName, err := r.findVendorNameTx(tx, targetVendorID, "target")
	if err != nil {
		return nil, nil, err
	}

	rows, err := tx.Query("SELECT id, name FROM equipment_models WHERE vendor_id = ? ORDER BY id", sourceVendorID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var plans []mergeModelPlan
	for rows.Next() {
		var p mergeModelPlan
		if err := rows.Scan(&p.id, &p.oldName); err != nil {
			return nil, nil, err
		}
		plans = append(plans, p)
	}

	occupied, err := r.getOccupiedModelNamesTx(tx, targetVendorID)
	if err != nil {
		return nil, nil, err
	}

	renamedItems := make([]models.VendorMergePreviewItem, 0)
	renamedCount := 0
	for i := range plans {
		nameForTarget := plans[i].oldName
		if _, exists := occupied[nameForTarget]; exists {
			nameForTarget = buildMergedModelNameFromSet(nameForTarget, sourceName, occupied)
			renamedCount++
			renamedItems = append(renamedItems, models.VendorMergePreviewItem{
				ModelID: plans[i].id,
				OldName: plans[i].oldName,
				NewName: nameForTarget,
			})
		}
		plans[i].nameForTarget = nameForTarget
		occupied[nameForTarget] = struct{}{}
	}

	return &models.VendorMergePreviewResult{
		SourceVendorID:   sourceVendorID,
		TargetVendorID:   targetVendorID,
		SourceVendorName: sourceName,
		TargetVendorName: targetName,
		MovedModels:      len(plans),
		RenamedModels:    renamedCount,
		RenamedItems:     renamedItems,
	}, plans, nil
}

func (r *VendorRepository) findVendorNameTx(tx *sql.Tx, vendorID int, role string) (string, error) {
	var name string
	if err := tx.QueryRow("SELECT name FROM vendors WHERE id = ?", vendorID).Scan(&name); err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("%s vendor not found", role)
		}
		return "", err
	}
	return name, nil
}

func (r *VendorRepository) getOccupiedModelNamesTx(tx *sql.Tx, vendorID int) (map[string]struct{}, error) {
	rows, err := tx.Query("SELECT name FROM equipment_models WHERE vendor_id = ?", vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	occupied := make(map[string]struct{})
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		occupied[name] = struct{}{}
	}
	return occupied, nil
}

func buildMergedModelNameFromSet(originalName, sourceVendorName string, occupied map[string]struct{}) string {
	base := strings.TrimSpace(originalName)
	if base == "" {
		base = "Unnamed Model"
	}
	tag := strings.TrimSpace(sourceVendorName)
	if tag == "" {
		tag = "merged"
	}
	candidate := fmt.Sprintf("%s (from %s)", base, tag)
	if _, exists := occupied[candidate]; !exists {
		return candidate
	}

	for i := 2; i < 10000; i++ {
		next := fmt.Sprintf("%s (from %s) (%d)", base, tag, i)
		if _, exists := occupied[next]; !exists {
			return next
		}
	}
	return fmt.Sprintf("%s (from %s) (%d)", base, tag, time.Now().UnixNano())
}

func (r *VendorRepository) GetDistinctCategories() ([]string, error) {
	rows, err := r.db.Query("SELECT DISTINCT category FROM equipment_models WHERE category != '' ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var cat string
		if err := rows.Scan(&cat); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, rows.Err()
}
