// Package notes reads and writes the existing RevNotes folder and note format.
package notes

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Store exposes operations on folders and UTF-8 .txt notes by name, not by path.
type Store struct {
	root *os.Root
	mu   sync.Mutex
}

// NewStore opens the notes directory (creating it if necessary).
func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

// Close releases the directory descriptor without exposing it as a binding.
func Close(s *Store) error { return s.root.Close() }

func component(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

func (s *Store) folder(name string) (*os.Root, error) {
	if !component(name) {
		return nil, fs.ErrInvalid
	}
	info, err := s.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fs.ErrInvalid
	}
	return s.root.OpenRoot(name)
}

func noteName(name string) bool { return component(name) && strings.HasSuffix(name, ".txt") }

func noteInfo(folder *os.Root, name string) (fs.FileInfo, error) {
	if !noteName(name) {
		return nil, fs.ErrInvalid
	}
	info, err := folder.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	return info, nil
}

func (s *Store) ListFolders() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := fs.ReadDir(s.root.FS(), ".")
	result := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			result = append(result, entry.Name())
		}
	}
	return result, err
}

func (s *Store) CreateFolder(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !component(name) {
		return fs.ErrInvalid
	}
	return s.root.Mkdir(name, 0755)
}

func (s *Store) RenameFolder(oldName, newName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(oldName)
	if err != nil {
		return err
	}
	defer folder.Close()
	if !component(newName) {
		return fs.ErrInvalid
	}
	if oldName == newName {
		return nil
	}
	if err := available(s.root, newName); err != nil {
		return err
	}
	return s.root.Rename(oldName, newName)
}

func (s *Store) DeleteFolder(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(name)
	if err != nil {
		return err
	}
	defer folder.Close()
	return s.root.RemoveAll(name)
}

func (s *Store) ListFiles(folderName string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(folderName)
	if err != nil {
		return nil, err
	}
	defer folder.Close()
	entries, err := fs.ReadDir(folder.FS(), ".")
	result := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && noteName(entry.Name()) {
			result = append(result, entry.Name())
		}
	}
	return result, err
}

func (s *Store) ReadFile(folderName, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(folderName)
	if err != nil {
		return "", err
	}
	defer folder.Close()
	if _, err := noteInfo(folder, name); err != nil {
		return "", err
	}
	data, err := folder.ReadFile(name)
	return string(data), err
}

func (s *Store) CreateFile(folderName, title string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(folderName)
	if err != nil {
		return "", err
	}
	defer folder.Close()
	if !component(title) {
		return "", fs.ErrInvalid
	}
	for i := 0; ; i++ {
		name := title + ".txt"
		if i > 0 {
			name = fmt.Sprintf("%s%d.txt", title, i)
		}
		file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return name, file.Close()
	}
}

func (s *Store) SaveFile(folderName, oldName, newName, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(folderName)
	if err != nil {
		return err
	}
	defer folder.Close()
	info, err := noteInfo(folder, oldName)
	if err != nil {
		return err
	}
	if !noteName(newName) {
		return fs.ErrInvalid
	}
	if oldName != newName {
		if err := available(folder, newName); err != nil {
			return err
		}
	}

	// Publish only a complete write; a rejected rename leaves both notes untouched.
	temp := ".revnotes-" + rand.Text()
	file, err := folder.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer folder.Remove(temp)
	_, err = file.WriteString(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if oldName == newName {
		return folder.Rename(temp, oldName)
	}
	// Link enforces no replacement even if another process creates newName first.
	if err := folder.Link(temp, newName); err != nil {
		return err
	}
	if err := folder.Remove(oldName); err != nil {
		return errors.Join(err, folder.Remove(newName))
	}
	return nil
}

func (s *Store) DeleteFile(folderName, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	folder, err := s.folder(folderName)
	if err != nil {
		return err
	}
	defer folder.Close()
	if _, err := noteInfo(folder, name); err != nil {
		return err
	}
	return folder.Remove(name)
}

func available(folder *os.Root, name string) error {
	_, err := folder.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		return fs.ErrExist
	}
	return err
}

// DefaultPath is also the location used by the Electron version on macOS.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents", "RevNotes", "RevNotes-Folders"), nil
}
