<p align="center">
  <img src="assets/banner.png" alt="envault banner" width="100%">
</p>

<p align="center">
  <a href="https://golang.org"><img src="https://img.shields.io/badge/Go-1.21+-00ADD8.svg?style=for-the-badge&logo=go&logoColor=white" alt="Go Version"></a>
  <a href="https://github.com/hariharen9/envault/blob/master/LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge" alt="License"></a>
  <a href="https://goreportcard.com/report/github.com/hariharen9/envault"><img src="https://goreportcard.com/badge/github.com/hariharen9/envault?style=for-the-badge" alt="Go Report Card"></a>
</p>

---

## 🔒 Your Secrets. Every Project. One Command.

`envault` is an **offline-first, encrypted vault** for your `.env` files — across every project, on every machine. Push `.env` files to an encrypted vault, pull them back on any machine, and never lose your secrets again. 

It is the missing link between *".env files are dangerous in git"* and *"I need a heavy SaaS secrets manager."*

---

## 💡 The Problem & The Solution

### The Problem
Every developer has dozens of local projects. Every project has `.env` or `.env.local` files containing API keys, database credentials, and secret tokens. These files are:
* **Not in git** (in `.gitignore`, as they should be).
* **Not backed up** (they live only on your current hard drive).
* **Not portable** (switching machines means recreating them from memory or Slack history).
* **Not versioned** (break a key? No undo/rollback button).

### The Solution
`envault` maintains a single, highly-secure **age-encrypted cross-project vault** (`~/.envault/vault.age`) on your machine, optionally synced to a private Git repository or any local path (e.g., USB drive).

* **Offline First**: Zero network requests required to read, write, or query secrets.
* **Atomic & Corrupt-Proof**: Uses OS file locking (`flock`) and safe temporary-file write swaps.
* **Restore Anywhere**: Wipe your laptop or switch jobs? Run `envault restore` to scan and resurrect every `.env` file across your machine in under **300ms**.

---

## 📊 Comparison

| Feature | `envault` | `dotenvx` | `git-crypt` | `Doppler` / `Vault` |
|:---|:---:|:---:|:---:|:---:|
| **Cross-Project Vault** | **✓** | ✗ | ✗ | ✓ |
| **Offline-First** | **✓** | ✓ | ✓ | ✗ |
| **Zero Server Required** | **✓** | ✓ | ✓ | ✗ |
| **Git-Optional** | **✓** | ✗ | ✗ | ✓ |
| **Machine Migration** | **✓** | ✗ | ✗ | ✗ |
| **Single Static Binary** | **✓** | ✗ | ✗ | ✓ |
| **Passphrase + SSH Key Support** | **✓** | ✗ | ✗ | ✗ |
| **Atomic Writes + Locking** | **✓** | ✗ | ✗ | ✓ |

---

## 🚀 Quick Start

### 1. Installation

Install via Go:
```bash
go install github.com/hariharen9/envault/cmd/envault@latest
```

*Alternatively, clone the repository and run `make install` to build and link.*

### 2. Initialize the Vault
Initialize your secure local vault:
```bash
envault init
```
This generates a secure key configuration, allowing you to encrypt with a custom passphrase or an existing SSH key (e.g. `id_ed25519`).

### 3. Push secrets from your project
Navigate to any project with `.env` files:
```bash
cd ~/projects/my-awesome-app
envault push
```
`envault` resolves the project identity using a stable resolution chain (starting with the project's git repository or directory signature) and securely packages and encrypts the `.env` files.

### 4. Restore secrets
Accidentally deleted your `.env`? Switch machines? Pull them back in one step:
```bash
envault pull
```

---

## 🛠️ Commands Reference

`envault` ships with a comprehensive CLI interface containing 21 commands styled with gorgeous Lipgloss TUI animations.

### Core Lifecycle
* **`envault init`**: Run once to initialize the vault, set passwords, or link a local SSH key.
* **`envault push [-m "message"] [--env <env>]`**: Encrypt and store all `.env` files from the current project directory into the vault.
* **`envault pull [--env <env>]`**: Decrypt and restore `.env` files back into the current project directory.
* **`envault run -- <command>`**: Inject secrets as environment variables directly at runtime *without* writing plaintext to disk (e.g., `envault run -- npm run dev`).

### Secret Manipulation (Key-Value & Utilities)
* **`envault add <KEY>=<VALUE> [--env <env>] [--file <file>]`**: Directly insert or update a single environment variable within the vault without touching local `.env` files.
* **`envault get <KEY> [--env <env>] [--file <file>]`**: Decrypt and output the value of a specific key from the vault to stdout.
* **`envault edit [--env <env>] [--file <file>]`**: Decrypt the vault file and open it in your default `$EDITOR` (e.g. vim/nano), then automatically encrypt and save changes back into the vault upon exit.
* **`envault list` (or `ls`) `[--env <env>] [--tag <tag>]`**: List all projects, environments, and metadata currently stored inside the vault.

### Inspection & Debugging
* **`envault diff`**: See a line-by-line comparison of your local `.env` vs the vault's copy (with sensitive variables automatically redacted).
* **`envault status`**: Show the sync status of local `.env` files and metadata of the active project.
* **`envault doctor`**: Check system configuration, git installation, OS keychains, and vault integrity issues.

### History, Tags & Travel
* **`envault history`**: List all historical snapshots of the current project.
* **`envault rollback <snapshot-id>`**: Rollback the project's environment files to a previous snapshot state.
* **`envault tag set <snapshot-id> <tag-name>`**: Label a specific historical snapshot with a tag (e.g., `release-v1.0.0`, `stable`).
* **`envault tag list`**: Show all tagged snapshots in the project.
* **`envault gc`**: Garbage collect and prune old snapshots to optimize space.

### Machine Migration & Synchronization
* **`envault restore`**: Scan your disk, match project identifiers, and restore all `.env` files across your entire filesystem.
* **`envault sync setup`**: Set up a synchronization backend (e.g. private Git repo or custom local folder).
* **`envault sync push / pull`**: Sync your encrypted local vault with the remote sync target.

### Project & Repository Integrations
* **`envault alias <name>`**: Set a stable identity for the current project. Writes a `.envault` manifest file to the current directory (which you commit to git) to guarantee consistent resolution across all machines.
* **`envault import <file> [--env <env>]`**: Import a `.env` file directly into the vault (without keeping a local file).
* **`envault export [--env <env>]`**: Decrypt and print the current environment's `.env` content directly to stdout for piping or redirection.
* **`envault hooks install`**: Set up custom git hooks (`pre-commit` warnings for raw env files, auto `post-checkout` vault syncs) in your project's `.git/hooks` folder.
* **`envault hooks remove`**: Clean up and remove git hooks from your local repository.

---

## ⚙️ Architecture & Safety

`envault` is designed with paranoia-level safety constraints:

1. **Zero Plaintext on Disk**: Secrets are decrypted in memory. Plaintext is only written back to disk during an explicit `envault pull` or `envault rollback`.
2. **File Locking**: A global lock file (`~/.envault/vault.age.lock`) ensures that concurrent `envault` executions never corrupt the vault state.
3. **Atomic Swaps**: Updates are written to a temporary sibling file (`vault.age.tmp`) and then atomically renamed to replace `vault.age`, ensuring a crash or power failure midway will never leave a half-written vault.
4. **Project Identity Resolution**: `envault` uses an 8-step resolution chain to identify project boundaries, checking for:
   * Local `.envault` identity files
   * Git remote URLs (e.g., `git@github.com:...`)
   * Package manifests (`package.json`, `go.mod`, `Cargo.toml`)
   * Absolute parent paths

---

## 🤝 Contributing

Contributions are very welcome! Please ensure:
* New commands include unit tests.
* Format rules match standard Go formatting (`go fmt`).
* Make targets (`make test`, `make build`) pass cleanly.

---

## 📄 License

Distributed under the MIT License. See [LICENSE](LICENSE) for more details.
