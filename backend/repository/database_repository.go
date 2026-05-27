package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"hh_eap_simualator/models"
)

type DatabaseRepository struct {
	*BaseRepository
}

func NewDatabaseRepository(db *sql.DB) *DatabaseRepository {
	return &DatabaseRepository{BaseRepository: NewBaseRepository(db)}
}

func (r *DatabaseRepository) ListTables() ([]models.DatabaseTable, error) {
	rows, err := r.db.Query(`
		SELECT name, type, sql, rootpage
		FROM sqlite_master
		WHERE type IN ('table', 'view')
		  AND name NOT LIKE 'sqlite_%'
		ORDER BY CASE type WHEN 'table' THEN 0 ELSE 1 END, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.DatabaseTable
	for rows.Next() {
		var item models.DatabaseTable
		if err := rows.Scan(&item.Name, &item.Type, &item.SQL, &item.RootPage); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range items {
		if count, err := r.countRows(items[i].Name); err == nil {
			items[i].RowCount = count
		}
	}
	return items, nil
}

func (r *DatabaseRepository) GetTableDetail(name string, limit int) (*models.DatabaseTableDetail, error) {
	var item models.DatabaseTableDetail
	err := r.db.QueryRow(`
		SELECT name, type, sql
		FROM sqlite_master
		WHERE type IN ('table', 'view')
		  AND name = ?
		LIMIT 1`, name).Scan(&item.Name, &item.Type, &item.SQL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if count, err := r.countRows(name); err == nil {
		item.RowCount = count
	}

	if columns, err := r.getColumns(name); err == nil {
		item.Columns = columns
	} else {
		return nil, err
	}

	if foreignKeys, err := r.getForeignKeys(name); err == nil {
		item.ForeignKeys = foreignKeys
	} else {
		return nil, err
	}

	if indexes, err := r.getIndexes(name); err == nil {
		item.Indexes = indexes
	} else {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if sampleRows, _, err := r.selectRows(fmt.Sprintf(`SELECT * FROM %s`, quoteIdentifier(name)), limit); err == nil {
		item.SampleRows = sampleRows
	} else {
		return nil, err
	}

	return &item, nil
}

func (r *DatabaseRepository) QuerySQL(query string, maxRows int) (*models.DatabaseQueryResult, error) {
	if maxRows <= 0 {
		maxRows = 100
	}
	if maxRows > 500 {
		maxRows = 500
	}

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := &models.DatabaseQueryResult{}
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result.Columns = columns

	items, rowCount, err := scanLimitedRows(rows, columns, maxRows+1)
	if err != nil {
		return nil, err
	}
	if rowCount > maxRows {
		result.HasMore = true
		items = items[:maxRows]
		rowCount = maxRows
	}
	result.Rows = items
	result.RowCount = rowCount
	return result, nil
}

func (r *DatabaseRepository) ExecuteSQL(query string) (*models.DatabaseExecuteResult, error) {
	result, err := r.db.Exec(query)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		rowsAffected = 0
	}
	lastInsertID, err := result.LastInsertId()
	if err != nil {
		lastInsertID = 0
	}

	return &models.DatabaseExecuteResult{
		RowsAffected: rowsAffected,
		LastInsertID: lastInsertID,
	}, nil
}

func (r *DatabaseRepository) countRows(tableName string) (int, error) {
	var count int
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", quoteIdentifier(tableName))
	if err := r.db.QueryRow(query).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *DatabaseRepository) getColumns(tableName string) ([]models.DatabaseColumn, error) {
	rows, err := r.db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, quotePragmaString(tableName)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.DatabaseColumn
	for rows.Next() {
		var item models.DatabaseColumn
		var notNull int
		var pk int
		var defaultValue sql.NullString
		if err := rows.Scan(&item.CID, &item.Name, &item.Type, &notNull, &defaultValue, &pk); err != nil {
			return nil, err
		}
		item.NotNull = notNull != 0
		item.PrimaryKey = pk != 0
		if defaultValue.Valid {
			value := defaultValue.String
			item.DefaultValue = &value
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *DatabaseRepository) getForeignKeys(tableName string) ([]models.DatabaseForeignKey, error) {
	rows, err := r.db.Query(fmt.Sprintf(`PRAGMA foreign_key_list(%s)`, quotePragmaString(tableName)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.DatabaseForeignKey
	for rows.Next() {
		var item models.DatabaseForeignKey
		if err := rows.Scan(&item.ID, &item.Seq, &item.Table, &item.From, &item.To, &item.OnUpdate, &item.OnDelete, &item.Match); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *DatabaseRepository) getIndexes(tableName string) ([]models.DatabaseIndex, error) {
	rows, err := r.db.Query(fmt.Sprintf(`PRAGMA index_list(%s)`, quotePragmaString(tableName)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.DatabaseIndex
	for rows.Next() {
		var item models.DatabaseIndex
		var unique int
		var partial int
		if err := rows.Scan(&item.Seq, &item.Name, &unique, &item.Origin, &partial); err != nil {
			return nil, err
		}
		item.Unique = unique != 0
		item.Partial = partial != 0
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range items {
		columns, err := r.getIndexColumns(items[i].Name)
		if err != nil {
			return nil, err
		}
		items[i].Columns = columns
	}
	return items, nil
}

func (r *DatabaseRepository) getIndexColumns(indexName string) ([]string, error) {
	rows, err := r.db.Query(fmt.Sprintf(`PRAGMA index_info(%s)`, quotePragmaString(indexName)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []string
	for rows.Next() {
		var seqNo int
		var cid int
		var name sql.NullString
		if err := rows.Scan(&seqNo, &cid, &name); err != nil {
			return nil, err
		}
		if name.Valid {
			items = append(items, name.String)
		}
	}
	return items, rows.Err()
}

func (r *DatabaseRepository) selectRows(query string, limit int) ([]map[string]interface{}, []string, error) {
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	items, _, err := scanLimitedRows(rows, columns, limit)
	if err != nil {
		return nil, nil, err
	}
	return items, columns, nil
}

func scanLimitedRows(rows *sql.Rows, columns []string, limit int) ([]map[string]interface{}, int, error) {
	values := make([]interface{}, len(columns))
	scanArgs := make([]interface{}, len(columns))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	var items []map[string]interface{}
	rowCount := 0
	for rows.Next() {
		if rowCount >= limit {
			break
		}
		if err := rows.Scan(scanArgs...); err != nil {
			return nil, 0, err
		}
		row := make(map[string]interface{}, len(columns))
		for i, column := range columns {
			row[column] = normalizeValue(values[i])
		}
		items = append(items, row)
		rowCount++
	}
	return items, rowCount, rows.Err()
}

func normalizeValue(value interface{}) interface{} {
	switch v := value.(type) {
	case nil:
		return nil
	case []byte:
		return string(v)
	default:
		return v
	}
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quotePragmaString(name string) string {
	return "'" + strings.ReplaceAll(name, "'", "''") + "'"
}
