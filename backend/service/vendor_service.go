package service

import (
	"database/sql"
	"errors"
	"fmt"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type VendorService struct {
	repo *repository.VendorRepository
}

func NewVendorService(db *sql.DB) *VendorService {
	return &VendorService{repo: repository.NewVendorRepository(db)}
}

func (s *VendorService) GetAll(params models.VendorQuery) ([]models.Vendor, int, error) {
	return s.repo.GetAll(params)
}

func (s *VendorService) GetAllSimple() ([]models.Vendor, error) {
	return s.repo.GetAllSimple()
}

func (s *VendorService) GetByID(id int) (*models.Vendor, error) {
	v, err := s.repo.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("vendor not found")
		}
		return nil, err
	}
	return v, nil
}

func (s *VendorService) Create(req *models.VendorRequest, userID int) (int64, error) {
	if dup, _ := s.repo.NameExists(req.Name, 0); dup {
		return 0, fmt.Errorf("vendor name '%s' already exists", req.Name)
	}
	v := &models.Vendor{
		Name:        req.Name,
		EnglishName: req.EnglishName,
		FullName:    req.FullName,
		Country:     req.Country,
		Website:     req.Website,
		Description: req.Description,
		UserID:      userID,
	}
	return s.repo.Create(v)
}

func (s *VendorService) Update(id int, req *models.VendorRequest) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return errors.New("vendor not found")
	}
	if dup, _ := s.repo.NameExists(req.Name, id); dup {
		return fmt.Errorf("vendor name '%s' already exists", req.Name)
	}
	v := &models.Vendor{
		ID:          id,
		Name:        req.Name,
		EnglishName: req.EnglishName,
		FullName:    req.FullName,
		Country:     req.Country,
		Website:     req.Website,
		Description: req.Description,
	}
	return s.repo.Update(v)
}

func (s *VendorService) Delete(id int) error {
	count, err := s.repo.ModelCount(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot delete vendor: %d equipment models are associated", count)
	}
	return s.repo.Delete(id)
}

func (s *VendorService) GetModelsByVendorID(vendorID int) ([]models.EquipmentModel, error) {
	return s.repo.GetModelsByVendorID(vendorID)
}

func (s *VendorService) GetAllModels(params models.EquipmentModelQuery) ([]models.EquipmentModel, int, error) {
	return s.repo.GetAllModels(params)
}

func (s *VendorService) GetAllModelsSimple() ([]models.EquipmentModel, error) {
	return s.repo.GetAllModelsSimple()
}

func (s *VendorService) GetModelByID(id int) (*models.EquipmentModel, error) {
	m, err := s.repo.GetModelByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("equipment model not found")
		}
		return nil, err
	}
	return m, nil
}

func (s *VendorService) CreateModel(req *models.EquipmentModelRequest, userID int) (int64, error) {
	if _, err := s.repo.GetByID(req.VendorID); err != nil {
		return 0, errors.New("vendor not found")
	}
	if dup, _ := s.repo.ModelNameExists(req.VendorID, req.Name, 0); dup {
		return 0, fmt.Errorf("model name '%s' already exists for this vendor", req.Name)
	}
	m := &models.EquipmentModel{
		VendorID:    req.VendorID,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		UserID:      userID,
	}
	return s.repo.CreateModel(m)
}

func (s *VendorService) UpdateModel(id int, req *models.EquipmentModelRequest) error {
	existing, err := s.repo.GetModelByID(id)
	if err != nil {
		return errors.New("equipment model not found")
	}
	if _, err := s.repo.GetByID(req.VendorID); err != nil {
		return errors.New("vendor not found")
	}
	if (existing.VendorID != req.VendorID || existing.Name != req.Name) && s.modelNameExists(req.VendorID, req.Name, id) {
		return fmt.Errorf("model name '%s' already exists for this vendor", req.Name)
	}
	m := &models.EquipmentModel{
		ID:          id,
		VendorID:    req.VendorID,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
	}
	return s.repo.UpdateModel(m)
}

func (s *VendorService) modelNameExists(vendorID int, name string, excludeID int) bool {
	dup, err := s.repo.ModelNameExists(vendorID, name, excludeID)
	return err == nil && dup
}

func (s *VendorService) DeleteModel(id int) error {
	return s.repo.DeleteModel(id)
}

func (s *VendorService) MergeVendors(req *models.VendorMergeRequest) (*models.VendorMergeResult, error) {
	if req.SourceVendorID <= 0 || req.TargetVendorID <= 0 {
		return nil, errors.New("vendor id is required")
	}
	if req.SourceVendorID == req.TargetVendorID {
		return nil, errors.New("source and target vendor cannot be the same")
	}
	return s.repo.MergeVendors(req.SourceVendorID, req.TargetVendorID)
}

func (s *VendorService) PreviewMergeVendors(req *models.VendorMergeRequest) (*models.VendorMergePreviewResult, error) {
	if req.SourceVendorID <= 0 || req.TargetVendorID <= 0 {
		return nil, errors.New("vendor id is required")
	}
	if req.SourceVendorID == req.TargetVendorID {
		return nil, errors.New("source and target vendor cannot be the same")
	}
	return s.repo.PreviewMergeVendors(req.SourceVendorID, req.TargetVendorID)
}

func (s *VendorService) GetCategories() ([]string, error) {
	cats, err := s.repo.GetDistinctCategories()
	if err != nil {
		return nil, err
	}
	if cats == nil {
		cats = []string{}
	}
	return cats, nil
}
