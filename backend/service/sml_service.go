package service

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"errors"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type SMLService struct {
	smlRepo *repository.SMLRepository
}

func NewSMLService(db *sql.DB) *SMLService {
	return &SMLService{
		smlRepo: repository.NewSMLRepository(db),
	}
}

func (s *SMLService) GetTree(userID int) ([]models.SMLNode, error) {
	return s.smlRepo.GetTree(userID)
}

func (s *SMLService) GetByID(id, userID int) (*models.SMLNode, error) {
	node, err := s.smlRepo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("SML node not found")
		}
		return nil, err
	}
	return node, nil
}

func (s *SMLService) Create(userID int, req *models.SMLNodeRequest) (int64, error) {
	return s.smlRepo.Create(userID, req)
}

func (s *SMLService) Update(id, userID int, req *models.SMLNodeRequest) error {
	return s.smlRepo.Update(id, userID, req)
}

func (s *SMLService) Delete(id, userID int) error {
	err := s.smlRepo.Delete(id, userID)
	if err != nil && err.Error() == "cannot delete node with children" {
		return errors.New("cannot delete folder with children")
	}
	return err
}

func (s *SMLService) CountChildren(id int) (int, error) {
	return s.smlRepo.CountChildren(id)
}

func (s *SMLService) DownloadFolder(folderID int) (*bytes.Buffer, string, error) {
	node, err := s.smlRepo.GetByID(folderID, 0)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("folder not found")
		}
		return nil, "", err
	}
	if node.Type != "folder" {
		return nil, "", errors.New("node is not a folder")
	}

	files, err := s.smlRepo.GetDescendantSMLFiles(folderID)
	if err != nil {
		return nil, "", err
	}
	if len(files) == 0 {
		return nil, "", errors.New("folder contains no SML files")
	}

	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	for _, f := range files {
		name := f.Name
		if !hasExtension(name, ".sml") {
			name += ".sml"
		}
		w, err := zw.Create(name)
		if err != nil {
			return nil, "", err
		}
		if _, err := w.Write([]byte(f.Content)); err != nil {
			return nil, "", err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, "", err
	}

	return buf, node.Name, nil
}

func hasExtension(name, ext string) bool {
	if len(name) < len(ext) {
		return false
	}
	return name[len(name)-len(ext):] == ext
}
