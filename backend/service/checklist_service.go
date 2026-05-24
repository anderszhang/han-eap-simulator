package service

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type ChecklistService struct {
	repo *repository.ChecklistRepository
}

func NewChecklistService(db *sql.DB) *ChecklistService {
	return &ChecklistService{repo: repository.NewChecklistRepository(db)}
}

func (s *ChecklistService) GetAll(params models.ChecklistQuery) ([]models.Checklist, int, error) {
	return s.repo.GetAll(params)
}

func (s *ChecklistService) GetAllNames() ([]models.Checklist, error) {
	return s.repo.GetAllNames()
}

func (s *ChecklistService) GetByID(id int, userID int) (*models.Checklist, error) {
	c, err := s.repo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("checklist not found")
		}
		return nil, err
	}
	return c, nil
}

func (s *ChecklistService) Create(req *models.ChecklistRequest, userID int) (int64, error) {
	c := &models.Checklist{
		Name:        req.Name,
		VendorID:    req.VendorID,
		Vendor:      req.Vendor,
		Model:       req.Model,
		Description: req.Description,
		DATAIDType:  req.DATAIDType,
		VIDType:     req.VIDType,
		RPTIDType:   req.RPTIDType,
		CEIDType:    req.CEIDType,
		ECIDType:    req.ECIDType,
		ALIDType:    req.ALIDType,
		RSDCType:    req.RSDCType,
		UserID:      userID,
	}
	id, err := s.repo.Create(c)
	if err != nil {
		return 0, err
	}
	if len(req.EngineIDs) > 0 {
		if err := s.repo.SetEngines(int(id), req.EngineIDs); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (s *ChecklistService) Update(id int, req *models.ChecklistRequest, userID int) error {
	c, err := s.repo.GetByID(id, userID)
	if err != nil {
		return errors.New("checklist not found")
	}
	c.Name = req.Name
	c.VendorID = req.VendorID
	c.Vendor = req.Vendor
	c.Model = req.Model
	c.Description = req.Description
	c.DATAIDType = req.DATAIDType
	c.VIDType = req.VIDType
	c.RPTIDType = req.RPTIDType
	c.CEIDType = req.CEIDType
	c.ECIDType = req.ECIDType
	c.ALIDType = req.ALIDType
	c.RSDCType = req.RSDCType
	c.UserID = userID
	if err := s.repo.Update(c); err != nil {
		return err
	}
	if req.EngineIDs != nil {
		return s.repo.SetEngines(id, req.EngineIDs)
	}
	return nil
}

func (s *ChecklistService) Delete(id int, userID int) error {
	return s.repo.Delete(id, userID)
}

func (s *ChecklistService) SetEngines(checklistID int, engineIDs []int, userID int) error {
	_, err := s.repo.GetByID(checklistID, userID)
	if err != nil {
		return errors.New("checklist not found")
	}
	return s.repo.SetEngines(checklistID, engineIDs)
}

func (s *ChecklistService) GetEngines(checklistID int) ([]int, error) {
	return s.repo.GetEngines(checklistID)
}

func (s *ChecklistService) GetVIDs(checklistID int) ([]models.ChecklistVID, error) {
	return s.repo.GetVIDs(checklistID)
}

func (s *ChecklistService) CreateVID(checklistID int, req *models.ChecklistVIDRequest) (int64, error) {
	if dup, _ := s.repo.VIDExistsByField(checklistID, "vid", req.VID, 0); dup {
		return 0, fmt.Errorf("VID %d already exists in this checklist", req.VID)
	}
	if req.Name != "" {
		if dup, _ := s.repo.VIDExistsByField(checklistID, "name", req.Name, 0); dup {
			return 0, fmt.Errorf("VID name '%s' already exists in this checklist", req.Name)
		}
	}
	v := &models.ChecklistVID{
		ChecklistID: checklistID,
		VID:         req.VID,
		Name:        req.Name,
		Value:       req.Value,
		Format:      req.Format,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.CreateVID(v)
}

func (s *ChecklistService) BatchCreateVIDs(checklistID int, reqs []models.ChecklistVIDRequest) (int, error) {
	items := make([]models.ChecklistVID, len(reqs))
	for i, req := range reqs {
		items[i] = models.ChecklistVID{
			ChecklistID: checklistID,
			VID:         req.VID,
			Name:        req.Name,
			Value:       req.Value,
			Format:      req.Format,
			Require:     req.Require != nil && *req.Require,
			Description: req.Description,
			SortOrder:   i + 1,
		}
	}
	if err := s.repo.BatchCreateVIDs(items); err != nil {
		return 0, err
	}
	return len(items), nil
}

func (s *ChecklistService) UpdateVID(id, checklistID int, req *models.ChecklistVIDRequest) error {
	if dup, _ := s.repo.VIDExistsByField(checklistID, "vid", req.VID, id); dup {
		return fmt.Errorf("VID %d already exists in this checklist", req.VID)
	}
	if req.Name != "" {
		if dup, _ := s.repo.VIDExistsByField(checklistID, "name", req.Name, id); dup {
			return fmt.Errorf("VID name '%s' already exists in this checklist", req.Name)
		}
	}
	v := &models.ChecklistVID{
		ID:          id,
		ChecklistID: checklistID,
		VID:         req.VID,
		Name:        req.Name,
		Value:       req.Value,
		Format:      req.Format,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.UpdateVID(v)
}

func (s *ChecklistService) DeleteVID(id, checklistID int) error {
	return s.repo.DeleteVID(id, checklistID)
}

func (s *ChecklistService) GetRPTIDs(checklistID int) ([]models.ChecklistRPTID, error) {
	return s.repo.GetRPTIDs(checklistID)
}

func (s *ChecklistService) CreateRPTID(checklistID int, req *models.ChecklistRPTIDRequest) (int64, error) {
	if dup, _ := s.repo.RPTIDExistsByField(checklistID, "rptid", req.RPTID, 0); dup {
		return 0, fmt.Errorf("RPTID %d already exists in this checklist", req.RPTID)
	}
	if req.Name != "" {
		if dup, _ := s.repo.RPTIDExistsByField(checklistID, "name", req.Name, 0); dup {
			return 0, fmt.Errorf("RPTID name '%s' already exists in this checklist", req.Name)
		}
	}
	v := &models.ChecklistRPTID{
		ChecklistID: checklistID,
		RPTID:       req.RPTID,
		Name:        req.Name,
		Links:       req.Links,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.CreateRPTID(v)
}

func (s *ChecklistService) UpdateRPTID(id, checklistID int, req *models.ChecklistRPTIDRequest) error {
	if dup, _ := s.repo.RPTIDExistsByField(checklistID, "rptid", req.RPTID, id); dup {
		return fmt.Errorf("RPTID %d already exists in this checklist", req.RPTID)
	}
	if req.Name != "" {
		if dup, _ := s.repo.RPTIDExistsByField(checklistID, "name", req.Name, id); dup {
			return fmt.Errorf("RPTID name '%s' already exists in this checklist", req.Name)
		}
	}
	v := &models.ChecklistRPTID{
		ID:          id,
		ChecklistID: checklistID,
		RPTID:       req.RPTID,
		Name:        req.Name,
		Links:       req.Links,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.UpdateRPTID(v)
}

func (s *ChecklistService) DeleteRPTID(id, checklistID int) error {
	return s.repo.DeleteRPTID(id, checklistID)
}

func (s *ChecklistService) GetCEIDs(checklistID int) ([]models.ChecklistCEID, error) {
	return s.repo.GetCEIDs(checklistID)
}

func (s *ChecklistService) CreateCEID(checklistID int, req *models.ChecklistCEIDRequest) (int64, error) {
	v := &models.ChecklistCEID{
		ChecklistID: checklistID,
		CEID:        req.CEID,
		Name:        req.Name,
		Links:       req.Links,
		Handler:     req.Handler,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.CreateCEID(v)
}

func (s *ChecklistService) UpdateCEID(id, checklistID int, req *models.ChecklistCEIDRequest) error {
	v := &models.ChecklistCEID{
		ID:          id,
		ChecklistID: checklistID,
		CEID:        req.CEID,
		Name:        req.Name,
		Links:       req.Links,
		Handler:     req.Handler,
		Require:     req.Require != nil && *req.Require,
		Description: req.Description,
	}
	return s.repo.UpdateCEID(v)
}

func (s *ChecklistService) DeleteCEID(id, checklistID int) error {
	return s.repo.DeleteCEID(id, checklistID)
}

func (s *ChecklistService) GetValueMaps(checklistID int) ([]models.ChecklistValueMap, error) {
	return s.repo.GetValueMaps(checklistID)
}

func (s *ChecklistService) CreateValueMap(checklistID int, req *models.ChecklistValueMapRequest) (int64, error) {
	v := &models.ChecklistValueMap{
		ChecklistID: checklistID,
		VIDName:     req.VIDName,
		Key:         req.Key,
		Value:       req.Value,
	}
	return s.repo.CreateValueMap(v)
}

func (s *ChecklistService) UpdateValueMap(id, checklistID int, req *models.ChecklistValueMapRequest) error {
	v := &models.ChecklistValueMap{
		ID:          id,
		ChecklistID: checklistID,
		VIDName:     req.VIDName,
		Key:         req.Key,
		Value:       req.Value,
	}
	return s.repo.UpdateValueMap(v)
}

func (s *ChecklistService) DeleteValueMap(id, checklistID int) error {
	return s.repo.DeleteValueMap(id, checklistID)
}

func (s *ChecklistService) ImportFromExcel(checklistID int, file io.Reader) error {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	sheetName := "DynamicReportDefine"
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("sheet '%s' not found in Excel file", sheetName)
	}

	var vids []models.ChecklistVID
	var rptids []models.ChecklistRPTID
	var ceids []models.ChecklistCEID

	currentType := ""
	vidOrder := 0
	rptidOrder := 0
	ceidOrder := 0

	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) == 0 {
			continue
		}

		dataType := getCell(row, 0)
		if dataType != "" {
			currentType = dataType
		}

		idStr := getCell(row, 1)
		name := getCell(row, 2)
		links := getCell(row, 3)
		valueFormat := getCell(row, 4)
		handler := getCell(row, 5)
		requireStr := getCell(row, 6)
		description := getCell(row, 7)

		if name == "" && idStr == "" {
			continue
		}

		isRequire := requireStr == "Y"

		switch currentType {
		case "VID":
			if idStr == "" {
				continue
			}
			vidVal, _ := strconv.Atoi(idStr)
			linksVal := links
			vids = append(vids, models.ChecklistVID{
				ChecklistID: checklistID,
				VID:         vidVal,
				Name:        name,
				Value:       linksVal,
				Format:      valueFormat,
				Require:     isRequire,
				Description: description,
				SortOrder:   vidOrder,
			})
			vidOrder++

		case "RPTID":
			if idStr == "" {
				continue
			}
			rptidVal, _ := strconv.Atoi(idStr)
			rptids = append(rptids, models.ChecklistRPTID{
				ChecklistID: checklistID,
				RPTID:       rptidVal,
				Name:        name,
				Links:       links,
				Require:     isRequire,
				Description: description,
				SortOrder:   rptidOrder,
			})
			rptidOrder++

		case "CEID":
			if idStr == "" {
				continue
			}
			ceidVal, _ := strconv.Atoi(idStr)
			ceids = append(ceids, models.ChecklistCEID{
				ChecklistID: checklistID,
				CEID:        ceidVal,
				Name:        name,
				Links:       links,
				Handler:     handler,
				Require:     isRequire,
				Description: description,
				SortOrder:   ceidOrder,
			})
			ceidOrder++
		}
	}

	if len(vids) == 0 && len(rptids) == 0 && len(ceids) == 0 {
		return errors.New("no valid VID/RPTID/CEID data found in DynamicReportDefine sheet")
	}

	if err := s.repo.BatchCreateVIDs(vids); err != nil {
		return fmt.Errorf("failed to import VIDs: %w", err)
	}
	if err := s.repo.BatchCreateRPTIDs(rptids); err != nil {
		return fmt.Errorf("failed to import RPTIDs: %w", err)
	}
	if err := s.repo.BatchCreateCEIDs(ceids); err != nil {
		return fmt.Errorf("failed to import CEIDs: %w", err)
	}

	valueMaps := s.parseValueMapSheet(f, checklistID)
	if len(valueMaps) > 0 {
		if err := s.repo.BatchCreateValueMaps(valueMaps); err != nil {
			return fmt.Errorf("failed to import ValueMaps: %w", err)
		}
	}

	return nil
}

func (s *ChecklistService) ExportToExcel(checklistID int, templatePath string) (*bytes.Buffer, string, error) {
	checklist, err := s.GetByID(checklistID, 0)
	if err != nil {
		return nil, "", err
	}

	f, err := excelize.OpenFile(templatePath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to open Excel template: %w", err)
	}
	defer f.Close()

	if err := s.writeDynamicReportSheet(f, checklistID); err != nil {
		return nil, "", err
	}
	if err := s.writeValueMapSheet(f, checklistID); err != nil {
		return nil, "", err
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, "", fmt.Errorf("failed to write Excel file: %w", err)
	}

	filename := sanitizeExcelFilename(checklist.Name)
	if filename == "" {
		filename = fmt.Sprintf("checklist_%d", checklistID)
	}
	return buf, filename + "_checklist.xlsm", nil
}

func (s *ChecklistService) writeDynamicReportSheet(f *excelize.File, checklistID int) error {
	const sheetName = "DynamicReportDefine"
	existingRows, err := f.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("sheet '%s' not found in Excel template", sheetName)
	}

	vids, err := s.GetVIDs(checklistID)
	if err != nil {
		return err
	}
	rptids, err := s.GetRPTIDs(checklistID)
	if err != nil {
		return err
	}
	ceids, err := s.GetCEIDs(checklistID)
	if err != nil {
		return err
	}

	endRow := maxInt(len(existingRows), len(vids)+len(rptids)+len(ceids)+1)
	clearSheetCells(f, sheetName, 2, endRow, 8)

	row := 2
	for _, item := range vids {
		writeChecklistRow(f, sheetName, row, "VID", item.VID, item.Name, item.Value, item.Format, "", item.Require, item.Description)
		row++
	}
	for _, item := range rptids {
		writeChecklistRow(f, sheetName, row, "RPTID", item.RPTID, item.Name, item.Links, "", "", item.Require, item.Description)
		row++
	}
	for _, item := range ceids {
		writeChecklistRow(f, sheetName, row, "CEID", item.CEID, item.Name, item.Links, "", item.Handler, item.Require, item.Description)
		row++
	}
	return nil
}

func (s *ChecklistService) writeValueMapSheet(f *excelize.File, checklistID int) error {
	const sheetName = "ValueMap"
	existingRows, err := f.GetRows(sheetName)
	if err != nil {
		return nil
	}

	items, err := s.GetValueMaps(checklistID)
	if err != nil {
		return err
	}
	endRow := maxInt(len(existingRows), len(items)+1)
	clearSheetCells(f, sheetName, 2, endRow, 3)

	for i, item := range items {
		row := i + 2
		f.SetCellValue(sheetName, cellName(1, row), item.VIDName)
		f.SetCellValue(sheetName, cellName(2, row), item.Key)
		f.SetCellValue(sheetName, cellName(3, row), item.Value)
	}
	return nil
}

func writeChecklistRow(f *excelize.File, sheetName string, row int, dataType string, id int, name, links, valueFormat, handler string, require bool, description string) {
	f.SetCellValue(sheetName, cellName(1, row), dataType)
	f.SetCellValue(sheetName, cellName(2, row), id)
	f.SetCellValue(sheetName, cellName(3, row), name)
	f.SetCellValue(sheetName, cellName(4, row), links)
	f.SetCellValue(sheetName, cellName(5, row), valueFormat)
	f.SetCellValue(sheetName, cellName(6, row), handler)
	if require {
		f.SetCellValue(sheetName, cellName(7, row), "Y")
	} else {
		f.SetCellValue(sheetName, cellName(7, row), "")
	}
	f.SetCellValue(sheetName, cellName(8, row), description)
}

func clearSheetCells(f *excelize.File, sheetName string, startRow, endRow, cols int) {
	if endRow < startRow {
		return
	}
	for row := startRow; row <= endRow; row++ {
		for col := 1; col <= cols; col++ {
			f.SetCellValue(sheetName, cellName(col, row), "")
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func cellName(col, row int) string {
	name, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return "A1"
	}
	return name
}

func sanitizeExcelFilename(name string) string {
	name = strings.TrimSpace(name)
	name = filepath.Base(name)
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_")
	return strings.TrimSpace(replacer.Replace(name))
}

func (s *ChecklistService) parseValueMapSheet(f *excelize.File, checklistID int) []models.ChecklistValueMap {
	rows, err := f.GetRows("ValueMap")
	if err != nil {
		return nil
	}
	var items []models.ChecklistValueMap
	currentVIDName := ""
	order := 0
	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) == 0 {
			continue
		}
		vidName := getCell(row, 0)
		if vidName != "" {
			currentVIDName = vidName
		}
		key := getCell(row, 1)
		value := getCell(row, 2)
		if currentVIDName == "" || key == "" {
			continue
		}
		items = append(items, models.ChecklistValueMap{
			ChecklistID: checklistID,
			VIDName:     currentVIDName,
			Key:         key,
			Value:       value,
			SortOrder:   order,
		})
		order++
	}
	return items
}

func getCell(row []string, idx int) string {
	if idx < len(row) {
		return strings.TrimSpace(row[idx])
	}
	return ""
}
