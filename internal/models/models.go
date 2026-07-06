package models

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type FaceModel struct {
	Time  int64       `json:"time"`
	Label string      `json:"label"`
	ID    int         `json:"id"`
	Data  [][]float64 `json:"data"`
}

type Store struct {
	modelsPath string
}

func NewStore(modelsDir string) *Store {
	return &Store{modelsPath: modelsDir}
}

func (s *Store) UserModelPath(user string) string {
	return filepath.Join(s.modelsPath, user+".dat")
}

func (s *Store) Load(user string) ([]FaceModel, [][]float64, error) {
	path := s.UserModelPath(user)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("no face model for user %s", user)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read model file: %w", err)
	}

	var models []FaceModel
	if err := json.Unmarshal(data, &models); err != nil {
		return nil, nil, fmt.Errorf("failed to parse model file: %w", err)
	}

	var encodings [][]float64
	for _, m := range models {
		encodings = append(encodings, m.Data...)
	}

	return models, encodings, nil
}

func (s *Store) Save(user string, models []FaceModel) error {
	path := s.UserModelPath(user)
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create models directory: %w", err)
	}

	data, err := json.MarshalIndent(models, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal models: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write model file: %w", err)
	}

	return nil
}

func (s *Store) Exists(user string) bool {
	_, err := os.Stat(s.UserModelPath(user))
	return err == nil
}

func (s *Store) Delete(user string) error {
	path := s.UserModelPath(user)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete model file: %w", err)
	}
	return nil
}

func NewModel(label string, nextID int, encodings []float64) FaceModel {
	return FaceModel{
		Time:  time.Now().Unix(),
		Label: label,
		ID:    nextID,
		Data:  [][]float64{encodings},
	}
}
