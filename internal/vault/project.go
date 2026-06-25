package vault

import (
	"fmt"
	"time"
)

// Project represents a project stored in the vault.
type Project struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Tags         []string               `json:"tags"`
	Environments map[string]*Environment `json:"environments"`
}

// Environment represents a named environment within a project (e.g., default, staging, production).
type Environment struct {
	Files []*EnvFile `json:"files"`
}

// EnvFile represents a single .env file tracked within an environment.
type EnvFile struct {
	Filename  string      `json:"filename"`
	Snapshots []*Snapshot `json:"snapshots"`
}

// AddProject adds a new project to the vault.
func (v *Vault) AddProject(id, name string) *Project {
	if v.Projects == nil {
		v.Projects = make(map[string]*Project)
	}

	p := &Project{
		ID:           id,
		Name:         name,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
		Tags:         []string{},
		Environments: make(map[string]*Environment),
	}
	v.Projects[id] = p
	return p
}

// GetProject retrieves a project by ID. Returns nil if not found.
func (v *Vault) GetProject(id string) *Project {
	if v.Projects == nil {
		return nil
	}
	return v.Projects[id]
}

// GetOrCreateProject retrieves a project by ID, creating it if it doesn't exist.
func (v *Vault) GetOrCreateProject(id, name string) *Project {
	if p := v.GetProject(id); p != nil {
		return p
	}
	return v.AddProject(id, name)
}

// RemoveProject removes a project from the vault.
func (v *Vault) RemoveProject(id string) error {
	if _, ok := v.Projects[id]; !ok {
		return fmt.Errorf("project %q not found in vault", id)
	}
	delete(v.Projects, id)
	return nil
}

// ListProjects returns all projects in the vault.
func (v *Vault) ListProjects() []*Project {
	projects := make([]*Project, 0, len(v.Projects))
	for _, p := range v.Projects {
		projects = append(projects, p)
	}
	return projects
}

// GetEnvironment retrieves or creates an environment for the project.
func (p *Project) GetEnvironment(name string) *Environment {
	if p.Environments == nil {
		p.Environments = make(map[string]*Environment)
	}

	env, ok := p.Environments[name]
	if !ok {
		env = &Environment{
			Files: []*EnvFile{},
		}
		p.Environments[name] = env
	}
	return env
}

// GetFile retrieves a file by name within an environment, or creates it.
func (e *Environment) GetFile(filename string) *EnvFile {
	for _, f := range e.Files {
		if f.Filename == filename {
			return f
		}
	}

	f := &EnvFile{
		Filename:  filename,
		Snapshots: []*Snapshot{},
	}
	e.Files = append(e.Files, f)
	return f
}

// FindFile retrieves a file by name. Returns nil if not found.
func (e *Environment) FindFile(filename string) *EnvFile {
	for _, f := range e.Files {
		if f.Filename == filename {
			return f
		}
	}
	return nil
}

// HasTag checks if the project has a specific tag.
func (p *Project) HasTag(tag string) bool {
	for _, t := range p.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// AddTag adds a tag to the project if it doesn't already exist.
func (p *Project) AddTag(tag string) {
	if !p.HasTag(tag) {
		p.Tags = append(p.Tags, tag)
		p.UpdatedAt = time.Now().UTC()
	}
}

// RemoveTag removes a tag from the project.
func (p *Project) RemoveTag(tag string) bool {
	for i, t := range p.Tags {
		if t == tag {
			p.Tags = append(p.Tags[:i], p.Tags[i+1:]...)
			p.UpdatedAt = time.Now().UTC()
			return true
		}
	}
	return false
}

// LatestSnapshot returns the most recent snapshot for a file, or nil.
func (f *EnvFile) LatestSnapshot() *Snapshot {
	if len(f.Snapshots) == 0 {
		return nil
	}
	return f.Snapshots[0]
}

// TotalFiles returns the total number of files across all environments.
func (p *Project) TotalFiles(envName string) int {
	if envName != "" {
		env, ok := p.Environments[envName]
		if !ok {
			return 0
		}
		return len(env.Files)
	}

	count := 0
	for _, env := range p.Environments {
		count += len(env.Files)
	}
	return count
}

// LatestPushTime returns the most recent push time across all environments.
func (p *Project) LatestPushTime() time.Time {
	var latest time.Time
	for _, env := range p.Environments {
		for _, f := range env.Files {
			if snap := f.LatestSnapshot(); snap != nil {
				if snap.PushedAt.After(latest) {
					latest = snap.PushedAt
				}
			}
		}
	}
	return latest
}

// TotalSize returns the total size of all latest snapshots in bytes.
func (p *Project) TotalSize(envName string) int64 {
	var total int64
	envs := p.Environments
	if envName != "" {
		env, ok := p.Environments[envName]
		if !ok {
			return 0
		}
		envs = map[string]*Environment{envName: env}
	}

	for _, env := range envs {
		for _, f := range env.Files {
			if snap := f.LatestSnapshot(); snap != nil {
				total += int64(len(snap.Content))
			}
		}
	}
	return total
}
