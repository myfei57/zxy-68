package store

import (
	"os"
	"path/filepath"
)

func (s *Store) Count() (int, error) {
	keys, err := s.ListAll()
	if err != nil {
		return 0, err
	}
	return len(keys), nil
}

func (s *Store) TotalBytes() (int64, error) {
	var total int64
	err := filepath.Walk(s.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	if err != nil && os.IsNotExist(err) {
		return 0, nil
	}
	return total, err
}
