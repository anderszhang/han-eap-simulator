package repository

import (
	"database/sql"
	"fmt"
	"time"

	"hh_eap_simualator/models"
)

type SMLRepository struct {
	*BaseRepository
}

func NewSMLRepository(db *sql.DB) *SMLRepository {
	return &SMLRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *SMLRepository) GetTree(userID int) ([]models.SMLNode, error) {
	var query string
	var args []interface{}
	if userID > 0 {
		query = `SELECT n.id, n.type, n.name, n.parent_id, n.content, n.template, n.node_type, n.user_id, u.username, n.create_time, n.update_time
			FROM sml_nodes n
			LEFT JOIN users u ON n.user_id = u.id
			WHERE n.user_id = ?
			ORDER BY n.type DESC, n.name ASC`
		args = []interface{}{userID}
	} else {
		query = `SELECT n.id, n.type, n.name, n.parent_id, n.content, n.template, n.node_type, n.user_id, u.username, n.create_time, n.update_time
			FROM sml_nodes n
			LEFT JOIN users u ON n.user_id = u.id
			ORDER BY n.type DESC, n.name ASC`
		args = []interface{}{}
	}

	rows, err := r.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nodes := make(map[int]*models.SMLNode)
	parentToChildren := make(map[int][]int)
	var rootOrder []int

	for rows.Next() {
		var n models.SMLNode
		var parentID sql.NullInt64
		err := rows.Scan(&n.ID, &n.Type, &n.Name, &parentID, &n.Content, &n.Template, &n.NodeType, &n.UserID, &n.Username, &n.CreateTime, &n.UpdateTime)
		if err != nil {
			return nil, err
		}

		if parentID.Valid {
			pid := int(parentID.Int64)
			n.ParentID = &pid
			parentToChildren[pid] = append(parentToChildren[pid], n.ID)
		} else {
			rootOrder = append(rootOrder, n.ID)
		}

		nodes[n.ID] = &n
	}

	var buildTree func(id int) models.SMLNode
	buildTree = func(id int) models.SMLNode {
		node := *nodes[id]
		if node.Template {
			node.IsProtected = true
		}
		childIDs := parentToChildren[id]
		node.Children = make([]models.SMLNode, 0, len(childIDs))
		for _, cid := range childIDs {
			node.Children = append(node.Children, buildTree(cid))
		}
		return node
	}

	rootNodes := make([]models.SMLNode, 0)
	for _, id := range rootOrder {
		rootNodes = append(rootNodes, buildTree(id))
	}

	return rootNodes, nil
}

func (r *SMLRepository) GetByID(id, userID int) (*models.SMLNode, error) {
	var n models.SMLNode
	var query string
	var args []interface{}
	if userID > 0 {
		query = `
			SELECT n.id, n.type, n.name, n.parent_id, n.content, n.template, n.node_type, n.user_id, u.username, n.create_time, n.update_time
			FROM sml_nodes n
			LEFT JOIN users u ON n.user_id = u.id
			WHERE n.id = ? AND n.user_id = ?`
		args = []interface{}{id, userID}
	} else {
		query = `
			SELECT n.id, n.type, n.name, n.parent_id, n.content, n.template, n.node_type, n.user_id, u.username, n.create_time, n.update_time
			FROM sml_nodes n
			LEFT JOIN users u ON n.user_id = u.id
			WHERE n.id = ?`
		args = []interface{}{id}
	}

	var parentID sql.NullInt64
	err := r.QueryRow(query, args...).Scan(&n.ID, &n.Type, &n.Name, &parentID, &n.Content, &n.Template, &n.NodeType, &n.UserID, &n.Username, &n.CreateTime, &n.UpdateTime)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if parentID.Valid {
		pid := int(parentID.Int64)
		n.ParentID = &pid
	}

	return &n, nil
}

func (r *SMLRepository) Create(userID int, req *models.SMLNodeRequest) (int64, error) {
	if req.Type == "folder" && req.Content != "" {
		return 0, fmt.Errorf("folder type cannot have content")
	}

	if req.Type == "sml" && req.Content == "" {
		return 0, fmt.Errorf("sml file must have content")
	}

	if req.ParentID != nil {
		var parentType string
		checkQuery := "SELECT type FROM sml_nodes WHERE id = ? AND user_id = ?"
		err := r.QueryRow(checkQuery, *req.ParentID, userID).Scan(&parentType)
		if err != nil {
			return 0, err
		}

		if parentType == "sml" {
			return 0, fmt.Errorf("cannot create child under sml file")
		}
	}

	createTime := time.Now().Format("2006-01-02 15:04:05")
	query := `INSERT INTO sml_nodes (type, name, parent_id, content, node_type, user_id, create_time, update_time) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.Exec(query, req.Type, req.Name, req.ParentID, req.Content, req.NodeType, userID, createTime, createTime)
	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (r *SMLRepository) Update(id, userID int, req *models.SMLNodeRequest) error {
	var nodeType string
	checkQuery := "SELECT type FROM sml_nodes WHERE id = ? AND user_id = ?"
	err := r.QueryRow(checkQuery, id, userID).Scan(&nodeType)
	if err != nil {
		return err
	}

	if req.Type != nodeType {
		return fmt.Errorf("cannot change node type")
	}

	if req.Type == "folder" && req.Content != "" {
		return fmt.Errorf("folder type cannot have content")
	}

	if req.Type == "sml" && req.Content == "" {
		return fmt.Errorf("sml file must have content")
	}

	if req.ParentID != nil {
		var parentType string
		checkParentQuery := "SELECT type FROM sml_nodes WHERE id = ? AND user_id = ?"
		err := r.QueryRow(checkParentQuery, *req.ParentID, userID).Scan(&parentType)
		if err != nil {
			return err
		}

		if parentType == "sml" {
			return fmt.Errorf("cannot move sml file under another sml file")
		}

		if *req.ParentID == id {
			return fmt.Errorf("cannot set parent to self")
		}
	}

	updateTime := time.Now().Format("2006-01-02 15:04:05")
	query := `UPDATE sml_nodes SET name = ?, parent_id = ?, content = ?, node_type = ?, update_time = ? WHERE id = ? AND user_id = ?`

	_, err = r.Exec(query, req.Name, req.ParentID, req.Content, req.NodeType, updateTime, id, userID)
	if err != nil {
		return err
	}

	return nil
}

func (r *SMLRepository) UpdateContent(id, userID int, content string) error {
	updateTime := time.Now().Format("2006-01-02 15:04:05")
	result, err := r.Exec(
		"UPDATE sml_nodes SET content = ?, update_time = ? WHERE id = ? AND user_id = ? AND type = 'sml'",
		content, updateTime, id, userID,
	)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("sml node not found")
	}
	return nil
}

func (r *SMLRepository) Delete(id, userID int) error {
	var template bool
	if err := r.QueryRow("SELECT template FROM sml_nodes WHERE id = ?", id).Scan(&template); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("node not found")
		}
		return err
	}
	if template {
		return fmt.Errorf("cannot delete template node")
	}

	var childCount int
	if err := r.QueryRow("SELECT COUNT(*) FROM sml_nodes WHERE parent_id = ?", id).Scan(&childCount); err != nil {
		return err
	}
	if childCount > 0 {
		return r.DeleteFolderTree(id)
	}

	_, err := r.Exec("DELETE FROM sml_nodes WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (r *SMLRepository) CountChildren(id int) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM sml_nodes WHERE parent_id = ?"
	err := r.QueryRow(query, id).Scan(&count)
	return count, err
}

func (r *SMLRepository) GetParentType(id, userID int) (string, error) {
	var parentType string
	query := "SELECT type FROM sml_nodes WHERE id = ? AND user_id = ?"
	err := r.QueryRow(query, id, userID).Scan(&parentType)
	return parentType, err
}

func (r *SMLRepository) FindRootFolder(name string) (int, bool, error) {
	var id int
	err := r.QueryRow("SELECT id FROM sml_nodes WHERE name = ? AND parent_id IS NULL", name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *SMLRepository) FindChildFolder(parentID int, namePattern string) (int, bool, error) {
	var id int
	err := r.QueryRow("SELECT id FROM sml_nodes WHERE parent_id = ? AND name LIKE ? AND type = 'folder' LIMIT 1", parentID, "%"+namePattern+"%").Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *SMLRepository) DeleteFolderTree(folderID int) error {
	// Collect all descendant IDs first to avoid cursor conflict
	var ids []int
	var collect func(pid int) error
	collect = func(pid int) error {
		rows, err := r.Query("SELECT id FROM sml_nodes WHERE parent_id = ?", pid)
		if err != nil {
			return err
		}
		defer rows.Close()
		var children []int
		for rows.Next() {
			var cid int
			if err := rows.Scan(&cid); err != nil {
				return err
			}
			children = append(children, cid)
		}
		for _, cid := range children {
			if err := collect(cid); err != nil {
				return err
			}
			ids = append(ids, cid)
		}
		return nil
	}
	if err := collect(folderID); err != nil {
		return err
	}
	// Delete children first, then root
	for _, id := range ids {
		if _, err := r.Exec("DELETE FROM sml_nodes WHERE id = ?", id); err != nil {
			return err
		}
	}
	_, err := r.Exec("DELETE FROM sml_nodes WHERE id = ?", folderID)
	return err
}

func (r *SMLRepository) DeleteFolderContents(folderID int) error {
	rows, err := r.Query("SELECT id FROM sml_nodes WHERE parent_id = ?", folderID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var childIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		childIDs = append(childIDs, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, id := range childIDs {
		if err := r.DeleteFolderTree(id); err != nil {
			return err
		}
	}
	return nil
}

func (r *SMLRepository) GetDescendantSMLFiles(folderID int) ([]models.SMLNode, error) {
	query := `SELECT id, type, name, parent_id, content FROM sml_nodes ORDER BY type DESC, name ASC`
	rows, err := r.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nodes := make(map[int]*models.SMLNode)
	parentToChildren := make(map[int][]int)

	for rows.Next() {
		var n models.SMLNode
		var parentID sql.NullInt64
		err := rows.Scan(&n.ID, &n.Type, &n.Name, &parentID, &n.Content)
		if err != nil {
			return nil, err
		}
		if parentID.Valid {
			pid := int(parentID.Int64)
			n.ParentID = &pid
			parentToChildren[pid] = append(parentToChildren[pid], n.ID)
		}
		nodes[n.ID] = &n
	}

	var result []models.SMLNode
	var collect func(id int, prefix string)
	collect = func(id int, prefix string) {
		node, ok := nodes[id]
		if !ok {
			return
		}
		if node.Type == "sml" {
			smlNode := *node
			smlNode.Name = prefix + smlNode.Name
			result = append(result, smlNode)
		}
		for _, cid := range parentToChildren[id] {
			childPrefix := prefix
			if node.Type == "folder" {
				childPrefix = prefix + node.Name + "/"
			}
			collect(cid, childPrefix)
		}
	}

	collect(folderID, "")
	return result, nil
}

func (r *SMLRepository) CopyFolderTree(sourceID int, newParentID int, skipName string, userID int) error {
	rows, err := r.Query("SELECT id, type, name, content, node_type FROM sml_nodes WHERE parent_id = ? ORDER BY type DESC, name", sourceID)
	if err != nil {
		return err
	}
	defer rows.Close()

	type child struct {
		id       int
		typ      string
		name     string
		content  string
		nodeType string
	}
	var children []child
	for rows.Next() {
		var c child
		if err := rows.Scan(&c.id, &c.typ, &c.name, &c.content, &c.nodeType); err != nil {
			return err
		}
		children = append(children, c)
	}

	for _, c := range children {
		if c.typ == "folder" && c.name == skipName {
			continue
		}
		createTime := time.Now().Format("2006-01-02 15:04:05")
		result, err := r.Exec(
			"INSERT INTO sml_nodes (type, name, parent_id, content, node_type, user_id, create_time, update_time) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			c.typ, c.name, newParentID, c.content, c.nodeType, userID, createTime, createTime,
		)
		if err != nil {
			return err
		}
		if c.typ == "folder" {
			newID, _ := result.LastInsertId()
			if err := r.CopyFolderTree(c.id, int(newID), skipName, userID); err != nil {
				return err
			}
		}
	}
	return nil
}
