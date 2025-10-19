package core

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

var errInvalidName = errors.New("invalid name")

// Manager owns filesystem operations under the goto base directory.
type Manager struct {
	BaseDir string
}

// ErrInvalidName reports an invalid workspace or project name.
var ErrInvalidName = errInvalidName

// EnsureBase makes sure the base directory exists.
func (m Manager) EnsureBase() error {
	return os.MkdirAll(m.BaseDir, 0o755)
}

// ValidateName ensures the provided value matches allowed pattern.
func ValidateName(name string) bool {
	if len(name) == 0 {
		return false
	}
	if name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for i := 1; i < len(name); i++ {
		switch c := name[i]; {
		case c >= 'a' && c <= 'z':
		case c >= '0' && c <= '9':
		case c == '-':
		default:
			return false
		}
	}
	return true
}

// ResolveWorkspace returns the absolute path for a workspace.
func (m Manager) ResolveWorkspace(name string) string {
	return filepath.Join(m.BaseDir, name)
}

// ResolveProject returns the absolute path for a project within the workspace.
func (m Manager) ResolveProject(workspace, project string) string {
	return filepath.Join(m.ResolveWorkspace(workspace), project)
}

// EnsureWorkspace ensures a workspace directory exists.
func (m Manager) EnsureWorkspace(workspace string) error {
	if !ValidateName(workspace) {
		return ErrInvalidName
	}

	path := m.ResolveWorkspace(workspace)
	err := os.MkdirAll(path, 0o755)
	if err != nil {
		return err
	}
	return nil
}

// CreateWorkspace creates a workspace directory if it does not exist.
func (m Manager) CreateWorkspace(workspace string) error {
	if !ValidateName(workspace) {
		return ErrInvalidName
	}
	if err := m.EnsureBase(); err != nil {
		return err
	}
	path := m.ResolveWorkspace(workspace)
	err := os.Mkdir(path, 0o755)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("workspace %q already exists", workspace)
		}
		return err
	}
	return nil
}

// CreateProject creates a project directory within a workspace.
func (m Manager) CreateProject(workspace, project string) error {
	if !ValidateName(workspace) {
		return ErrInvalidName
	}
	if !ValidateName(project) {
		return ErrInvalidName
	}

	wsPath := m.ResolveWorkspace(workspace)
	if err := os.MkdirAll(wsPath, 0o755); err != nil {
		return err
	}
	projectPath := filepath.Join(wsPath, project)
	err := os.Mkdir(projectPath, 0o755)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("project %q already exists in workspace %q", project, workspace)
		}
		return err
	}
	return nil
}

// WorkspaceExists checks if the workspace directory exists.
func (m Manager) WorkspaceExists(workspace string) (bool, error) {
	_, err := os.Stat(m.ResolveWorkspace(workspace))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// ProjectExists checks if a project exists.
func (m Manager) ProjectExists(workspace, project string) (bool, error) {
	_, err := os.Stat(m.ResolveProject(workspace, project))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// ListWorkspaces returns sorted workspace names.
func (m Manager) ListWorkspaces() ([]string, error) {
	if err := m.EnsureBase(); err != nil {
		return nil, err
	}
	entries, err := readDirNames(m.BaseDir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	return entries, err
}

// ListProjects returns sorted project names within a workspace.
func (m Manager) ListProjects(workspace string) ([]string, error) {
	if !ValidateName(workspace) {
		return nil, ErrInvalidName
	}
	path := m.ResolveWorkspace(workspace)
	entries, err := readDirNames(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("workspace %q does not exist", workspace)
	}
	return entries, err
}

// RemoveProject removes a project directory recursively.
func (m Manager) RemoveProject(workspace, project string) error {
	if !ValidateName(workspace) || !ValidateName(project) {
		return ErrInvalidName
	}
	exists, err := m.ProjectExists(workspace, project)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("project %q does not exist in workspace %q", project, workspace)
	}
	path := m.ResolveProject(workspace, project)
	err = os.RemoveAll(path)
	if err != nil {
		return err
	}
	return nil
}

// RemoveWorkspace removes a workspace directory recursively.
func (m Manager) RemoveWorkspace(workspace string) error {
	if !ValidateName(workspace) {
		return ErrInvalidName
	}
	exists, err := m.WorkspaceExists(workspace)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("workspace %q does not exist", workspace)
	}
	err = os.RemoveAll(m.ResolveWorkspace(workspace))
	if err != nil {
		return err
	}
	return nil
}

func readDirNames(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
