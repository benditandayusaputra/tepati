package files

import (
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
)

const (
	directoryMode = 0o750
	fileMode      = 0o640
)

var (
	ErrInvalidKey = errors.New("invalid storage key")
	validKey      = regexp.MustCompile(`^[a-z0-9-]+(/[a-z0-9-]+)*\.(jpg|png|pdf)$`)
)

type DiskStorage struct {
	root string
}

func NewDiskStorage(root string) (DiskStorage, error) {
	if err := os.MkdirAll(root, directoryMode); err != nil {
		return DiskStorage{}, fmt.Errorf("create storage root: %w", err)
	}
	return DiskStorage{root: root}, nil
}

func (s DiskStorage) Put(key string, data []byte) (err error) {
	root, err := s.open(key)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err := root.MkdirAll(path.Dir(key), directoryMode); err != nil {
		return fmt.Errorf("create storage folder: %w", err)
	}
	if err := root.WriteFile(key, data, fileMode); err != nil {
		return fmt.Errorf("write stored file: %w", err)
	}
	return nil
}

func (s DiskStorage) Get(key string) (data []byte, err error) {
	root, err := s.open(key)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err = root.ReadFile(key)
	if err != nil {
		return nil, fmt.Errorf("read stored file: %w", err)
	}
	return data, nil
}

func (s DiskStorage) open(key string) (*os.Root, error) {
	if !validKey.MatchString(key) {
		return nil, ErrInvalidKey
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, fmt.Errorf("open storage root: %w", err)
	}
	return root, nil
}
