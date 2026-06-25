package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
)

// GitBackend syncs the vault to a private Git repository.
type GitBackend struct {
	repoURL       string
	branch        string
	pathInRepo    string
	commitMessage string
	localDir      string // temporary clone directory
}

// NewGitBackend creates a new Git sync backend.
func NewGitBackend(repoURL, branch, pathInRepo, commitMessage string) *GitBackend {
	if branch == "" {
		branch = "main"
	}
	if pathInRepo == "" {
		pathInRepo = "vault.age"
	}
	if commitMessage == "" {
		commitMessage = "envault: update {timestamp}"
	}

	home, _ := os.UserHomeDir()
	localDir := filepath.Join(home, ".envault", ".sync-repo")

	return &GitBackend{
		repoURL:       repoURL,
		branch:        branch,
		pathInRepo:    pathInRepo,
		commitMessage: commitMessage,
		localDir:      localDir,
	}
}

func (g *GitBackend) Name() string {
	return "git"
}

func (g *GitBackend) Configure(config map[string]string) error {
	if v, ok := config["repo"]; ok {
		g.repoURL = v
	}
	if v, ok := config["branch"]; ok {
		g.branch = v
	}
	if v, ok := config["path"]; ok {
		g.pathInRepo = v
	}
	if v, ok := config["commit_message"]; ok {
		g.commitMessage = v
	}
	return nil
}

func (g *GitBackend) Push(vaultPath string) error {
	// Read vault file
	vaultData, err := os.ReadFile(vaultPath)
	if err != nil {
		return fmt.Errorf("could not read vault: %w", err)
	}

	// Clone or open repo
	repo, err := g.openOrClone()
	if err != nil {
		return fmt.Errorf("could not access repository: %w", err)
	}

	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("could not get worktree: %w", err)
	}

	// Pull latest changes
	err = wt.Pull(&git.PullOptions{
		RemoteName: "origin",
		Auth:       g.getAuth(),
	})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		// Not critical, continue
	}

	// Write vault file
	destPath := filepath.Join(g.localDir, g.pathInRepo)
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0700); err != nil {
		return fmt.Errorf("could not create directory: %w", err)
	}
	if err := os.WriteFile(destPath, vaultData, 0600); err != nil {
		return fmt.Errorf("could not write vault to repo: %w", err)
	}

	// Stage file
	_, err = wt.Add(g.pathInRepo)
	if err != nil {
		return fmt.Errorf("could not stage vault file: %w", err)
	}

	// Check if there are changes to commit
	status, err := wt.Status()
	if err != nil {
		return fmt.Errorf("could not get status: %w", err)
	}

	if status.IsClean() {
		return nil // Nothing to push
	}

	// Commit
	msg := strings.Replace(g.commitMessage, "{timestamp}", time.Now().UTC().Format(time.RFC3339), 1)
	_, err = wt.Commit(msg, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "envault",
			Email: "envault@local",
			When:  time.Now(),
		},
	})
	if err != nil {
		return fmt.Errorf("could not commit: %w", err)
	}

	// Push
	err = repo.Push(&git.PushOptions{
		RemoteName: "origin",
		Auth:       g.getAuth(),
	})
	if err != nil {
		return fmt.Errorf("could not push: %w", err)
	}

	return nil
}

func (g *GitBackend) Pull(vaultPath string) error {
	// Clone or open repo
	repo, err := g.openOrClone()
	if err != nil {
		return fmt.Errorf("could not access repository: %w", err)
	}

	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("could not get worktree: %w", err)
	}

	// Pull latest
	err = wt.Pull(&git.PullOptions{
		RemoteName: "origin",
		Auth:       g.getAuth(),
	})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return fmt.Errorf("could not pull: %w", err)
	}

	// Read vault file from repo
	srcPath := filepath.Join(g.localDir, g.pathInRepo)
	vaultData, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("vault file not found in repository: %w", err)
	}

	// Write to local vault location
	dir := filepath.Dir(vaultPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("could not create vault directory: %w", err)
	}

	// Atomic write
	tmpPath := vaultPath + ".tmp"
	if err := os.WriteFile(tmpPath, vaultData, 0600); err != nil {
		return fmt.Errorf("could not write vault: %w", err)
	}
	if err := os.Rename(tmpPath, vaultPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("could not finalize vault write: %w", err)
	}

	return nil
}

func (g *GitBackend) Status() (*SyncStatus, error) {
	status := &SyncStatus{
		Backend: "git",
	}

	// Check if local clone exists
	if _, err := os.Stat(g.localDir); os.IsNotExist(err) {
		status.Message = "Not synced yet. Run 'envault sync push' to start."
		return status, nil
	}

	repo, err := git.PlainOpen(g.localDir)
	if err != nil {
		status.Message = "Sync repository corrupted. Run 'envault sync setup' to reconfigure."
		return status, nil
	}

	// Get last commit time
	ref, err := repo.Head()
	if err == nil {
		commit, err := repo.CommitObject(ref.Hash())
		if err == nil {
			status.LastSync = commit.Author.When
			status.RemoteExists = true
			status.InSync = true
		}
	}

	status.Message = fmt.Sprintf("Synced to %s", g.repoURL)
	return status, nil
}

func (g *GitBackend) openOrClone() (*git.Repository, error) {
	// Try to open existing clone
	repo, err := git.PlainOpen(g.localDir)
	if err == nil {
		return repo, nil
	}

	// Clone fresh
	if err := os.MkdirAll(filepath.Dir(g.localDir), 0700); err != nil {
		return nil, err
	}

	// Remove any partial clone
	os.RemoveAll(g.localDir)

	repo, err = git.PlainClone(g.localDir, false, &git.CloneOptions{
		URL:        g.repoURL,
		Auth:       g.getAuth(),
		RemoteName: "origin",
	})
	if err != nil {
		// If clone fails, try initializing a new repo
		repo, err = git.PlainInit(g.localDir, false)
		if err != nil {
			return nil, fmt.Errorf("could not initialize repository: %w", err)
		}

		// Add remote
		_, err = repo.CreateRemote(&gitconfig.RemoteConfig{
			Name: "origin",
			URLs: []string{g.repoURL},
		})
		if err != nil {
			return nil, fmt.Errorf("could not add remote: %w", err)
		}
	}

	return repo, nil
}

func (g *GitBackend) getAuth() transport.AuthMethod {
	// Try SSH key first
	if strings.HasPrefix(g.repoURL, "git@") || strings.Contains(g.repoURL, "ssh://") {
		home, _ := os.UserHomeDir()
		for _, keyName := range []string{"id_ed25519", "id_rsa"} {
			keyPath := filepath.Join(home, ".ssh", keyName)
			auth, err := ssh.NewPublicKeysFromFile("git", keyPath, "")
			if err == nil {
				return auth
			}
		}
	}

	// Try HTTPS token from environment
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		return &http.BasicAuth{
			Username: "envault",
			Password: token,
		}
	}
	if token := os.Getenv("GIT_TOKEN"); token != "" {
		return &http.BasicAuth{
			Username: "envault",
			Password: token,
		}
	}

	return nil // Let git use credential manager
}
