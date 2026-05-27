package service

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type DatabaseService struct {
	repo *repository.DatabaseRepository
}

func NewDatabaseService(db *sql.DB) *DatabaseService {
	return &DatabaseService{repo: repository.NewDatabaseRepository(db)}
}

func (s *DatabaseService) ListTables() ([]models.DatabaseTable, error) {
	items, err := s.repo.ListTables()
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.DatabaseTable{}
	}
	return items, nil
}

func (s *DatabaseService) GetTableDetail(name string, limit int) (*models.DatabaseTableDetail, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("table name is required")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	detail, err := s.repo.GetTableDetail(name, limit)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("table not found")
		}
		return nil, err
	}
	if detail.SampleRows == nil {
		detail.SampleRows = []map[string]interface{}{}
	}
	return detail, nil
}

func (s *DatabaseService) QuerySQL(sqlText string, limit int) (*models.DatabaseQueryResult, error) {
	query, err := normalizeSQL(sqlText)
	if err != nil {
		return nil, err
	}
	if !isQuerySQL(query) {
		return nil, errors.New("query SQL must start with SELECT, WITH, PRAGMA, or EXPLAIN")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	result, err := s.repo.QuerySQL(query, limit)
	if err != nil {
		return nil, err
	}
	if result.Rows == nil {
		result.Rows = []map[string]interface{}{}
	}
	if result.Columns == nil {
		result.Columns = []string{}
	}
	return result, nil
}

func (s *DatabaseService) ExecuteSQL(sqlText string) (*models.DatabaseExecuteResult, error) {
	statement, err := normalizeSQL(sqlText)
	if err != nil {
		return nil, err
	}
	if isQuerySQL(statement) {
		return nil, errors.New("execute SQL must not be a query statement")
	}
	result, err := s.repo.ExecuteSQL(statement)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func normalizeSQL(sqlText string) (string, error) {
	stmt := strings.TrimSpace(sqlText)
	if stmt == "" {
		return "", errors.New("sql is required")
	}
	if strings.HasSuffix(stmt, ";") {
		stmt = strings.TrimSpace(strings.TrimSuffix(stmt, ";"))
	}
	if strings.Contains(stmt, ";") {
		return "", errors.New("only a single SQL statement is allowed")
	}
	return stmt, nil
}

func isQuerySQL(sqlText string) bool {
	upper := strings.ToUpper(strings.TrimSpace(sqlText))
	return strings.HasPrefix(upper, "SELECT ") ||
		strings.HasPrefix(upper, "SELECT\t") ||
		strings.HasPrefix(upper, "SELECT\n") ||
		upper == "SELECT" ||
		strings.HasPrefix(upper, "WITH ") ||
		strings.HasPrefix(upper, "WITH\t") ||
		strings.HasPrefix(upper, "WITH\n") ||
		upper == "WITH" ||
		strings.HasPrefix(upper, "PRAGMA ") ||
		strings.HasPrefix(upper, "PRAGMA\t") ||
		strings.HasPrefix(upper, "PRAGMA\n") ||
		upper == "PRAGMA" ||
		strings.HasPrefix(upper, "EXPLAIN ") ||
		upper == "EXPLAIN"
}

func (s *DatabaseService) GetTableNames() ([]string, error) {
	items, err := s.ListTables()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names, nil
}

func (s *DatabaseService) PreviewQuery(sqlText string) (string, error) {
	stmt, err := normalizeSQL(sqlText)
	if err != nil {
		return "", err
	}
	if !isQuerySQL(stmt) {
		return "", fmt.Errorf("query SQL must start with SELECT, WITH, PRAGMA, or EXPLAIN")
	}
	return stmt, nil
}
