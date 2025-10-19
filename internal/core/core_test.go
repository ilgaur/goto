package core_test

import (
	"os"
	"path/filepath"
	"testing"

	"goto/internal/core"
)

func TestValidateName(t *testing.T) {
	valid := []string{"alpha", "test-1", "client"}
	for _, name := range valid {
		if !core.ValidateName(name) {
			t.Fatalf("expected %q to be valid", name)
		}
	}

	invalid := []string{"Alpha", "123test", "test_", "", "with space"}
	for _, name := range invalid {
		if core.ValidateName(name) {
			t.Fatalf("expected %q to be invalid", name)
		}
	}
}

func TestCreateWorkspace(t *testing.T) {
	base := t.TempDir()
	manager := core.Manager{BaseDir: base}

	if err := manager.CreateWorkspace("work"); err != nil {
		t.Fatalf("create workspace failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "work")); err != nil {
		t.Fatalf("workspace not created: %v", err)
	}
	if err := manager.CreateWorkspace("work"); err == nil {
		t.Fatalf("expected error on duplicate workspace")
	}
}

func TestCreateProject(t *testing.T) {
	base := t.TempDir()
	manager := core.Manager{BaseDir: base}

	if err := manager.CreateProject("default", "project"); err != nil {
		t.Fatalf("create project failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "default", "project")); err != nil {
		t.Fatalf("project not created: %v", err)
	}
	if err := manager.CreateProject("default", "project"); err == nil {
		t.Fatalf("expected error on duplicate project")
	}
}

func TestListAndRemove(t *testing.T) {
	base := t.TempDir()
	manager := core.Manager{BaseDir: base}

	if err := manager.CreateWorkspace("work"); err != nil {
		t.Fatalf("create workspace failed: %v", err)
	}
	if err := manager.CreateProject("work", "alpha"); err != nil {
		t.Fatalf("create project failed: %v", err)
	}
	if err := manager.CreateProject("work", "beta"); err != nil {
		t.Fatalf("create project failed: %v", err)
	}

	workspaces, err := manager.ListWorkspaces()
	if err != nil {
		t.Fatalf("list workspaces failed: %v", err)
	}
	if len(workspaces) != 1 || workspaces[0] != "work" {
		t.Fatalf("unexpected workspaces: %v", workspaces)
	}

	projects, err := manager.ListProjects("work")
	if err != nil {
		t.Fatalf("list projects failed: %v", err)
	}
	if len(projects) != 2 || projects[0] != "alpha" || projects[1] != "beta" {
		t.Fatalf("unexpected projects: %v", projects)
	}

	if err := manager.RemoveProject("work", "alpha"); err != nil {
		t.Fatalf("remove project failed: %v", err)
	}
	if err := manager.RemoveProject("work", "alpha"); err == nil {
		t.Fatalf("expected error on removing non-existent project")
	}

	if err := manager.RemoveWorkspace("work"); err != nil {
		t.Fatalf("remove workspace failed: %v", err)
	}
	if err := manager.RemoveWorkspace("work"); err == nil {
		t.Fatalf("expected error on removing missing workspace")
	}
}
