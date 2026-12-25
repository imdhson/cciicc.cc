package storage

import (
	"os"
	"path/filepath"
	"strings"
)

func LogOpenFile(address string) (*os.File, error) {
	return os.OpenFile(address, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
}

func CreateFile(address string) (*os.File, error) {
	file, f_err := os.Create(address)
	return file, f_err
}

func OpenFile(address string) (*os.File, error) {
	file, f_err := os.Open(address)
	return file, f_err
}

// WriteFileAtomic writes data to a temporary file and renames it into place.
func WriteFileAtomic(address string, data []byte, perm os.FileMode) error {
	tmp := address + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, address); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func DeleteAll_space_qr() error {
	return os.RemoveAll("wwwfiles/assets/space_qr")
}

func MakeDir_space_qr() error {
	return os.MkdirAll("wwwfiles/assets/space_qr", 0755)
}

func MakeDir_host_file() error {
	return os.MkdirAll("wwwfiles/host_file", 0755)
}

func Delete_space_qr(space_id string) error {
	safeID := filepath.Base(space_id)
	if safeID == "." || safeID == "/" || safeID == "" {
		return os.ErrInvalid
	}
	return os.Remove(filepath.Join("wwwfiles", "assets", "space_qr", safeID+".png"))
}

func Delete_space_host_file(space_id string) error {
	safeID := filepath.Base(space_id)
	if safeID == "." || safeID == "/" || safeID == "" {
		return os.ErrInvalid
	}
	err := filepath.Walk("wwwfiles/host_file/", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasPrefix(info.Name(), safeID+".") {
			file_remove_err := os.Remove(path)
			if file_remove_err != nil {
				return file_remove_err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}
