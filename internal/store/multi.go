package store

import (
	"os"
	"path/filepath"
)

func (s *Store) Delete(key string) error {
	err := os.Remove(s.Path(key))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Store) ListAll() ([]string, error) {
	keys := make([]string, 0)
	if err := filepath.Walk(s.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(info.Name()) != ".json" {
			return nil
		}
		rel, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		key := rel[:len(rel)-len(".json")]
		keys = append(keys, filepath.ToSlash(key))
		return nil
	}); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return keys, nil
}
