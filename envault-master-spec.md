# envault — Master Specification
### The offline-first, cross-project `.env` secrets manager

**Version:** 1.0 (Initial)
**Author:** Hariharen S S
**Stack:** Go · age encryption · Bubble Tea TUI
**Tagline:** *"Your secrets. Every project. One command."*

---

## Table of Contents

1. [Vision & Philosophy](#1-vision--philosophy)
2. [Target Users](#2-target-users)
3. [Core Concepts & Mental Model](#3-core-concepts--mental-model)
4. [Project Identity Resolution](#4-project-identity-resolution)
5. [Architecture Overview](#5-architecture-overview)
6. [Vault Data Model](#6-vault-data-model)
7. [Encryption Design](#7-encryption-design)
8. [Command Reference (Full)](#8-command-reference-full)
9. [TUI Design System](#9-tui-design-system)
10. [UX Flows & Interaction Design](#10-ux-flows--interaction-design)
11. [Sync Backends](#11-sync-backends)
12. [Configuration System](#12-configuration-system)
13. [Git Hooks Integration](#13-git-hooks-integration)
14. [Multi-Environment Support](#14-multi-environment-support)
15. [Team & Sharing Features](#15-team--sharing-features)
16. [Error Handling & Recovery](#16-error-handling--recovery)
17. [Security Model](#17-security-model)
18. [Performance Targets](#18-performance-targets)
19. [Go Project Structure](#19-go-project-structure)
20. [Dependency Manifest](#20-dependency-manifest)
21. [CLI Output Design](#21-cli-output-design)
22. [Installation & Distribution](#22-installation--distribution)
23. [Testing Strategy](#23-testing-strategy)
24. [Phased Roadmap](#24-phased-roadmap)
25. [Open Source & Community Strategy](#25-open-source--community-strategy)
26. [README Draft](#26-readme-draft)
27. [Edge Cases & Known Limitations](#27-edge-cases--known-limitations)
28. [Comparison Table (Final)](#28-comparison-table-final)
29. [Future Vision (v3+)](#29-future-vision-v3)
30. [Appendix: Sample Vault JSON Schema](#30-appendix-sample-vault-json-schema)

---

## 1. Vision & Philosophy

### The Problem

Every developer has a folder full of projects. Every project has `.env` or `.env.local` files. Those `.env` files are:

- **Not in git** (they're in `.gitignore`, as they should be)
- **Not backed up** (they live only on the machine)
- **Not portable** (switching machines means recreating them from memory)
- **Not versioned** (when you break something by changing a key, there's no rollback)
- **Not shareable safely** (teams Slack or WhatsApp them, in plain text)

The existing solutions are either:
- **Per-project** (dotenvx, git-crypt): you still lose everything if you lose the machine
- **Server-required** (Doppler, Infisical): can't work offline, need accounts, need infra
- **Too heavy** (HashiCorp Vault): designed for production infra, not local dev
- **Archived** (original envault): Laravel PHP web app, very different category

### The Solution

**envault** is a single binary CLI that maintains an **encrypted cross-project vault** on your machine, optionally synced to any backend you control. It knows about all your projects, all their `.env` files, and can restore any of them — on any machine — in seconds.

It is the missing link between "`.env` files are dangerous in git" and "I need a full SaaS secrets manager."

### Design Philosophy

1. **Offline first, always.** No network call should ever block `envault push` or `envault pull`. Sync is a separate, deliberate action.
2. **Zero config to start.** `envault init` → `envault push` → done. No project IDs, no YAML files, no config per repo.
3. **Git-optional, not git-required.** Works beautifully with git. Works just as well without it.
4. **The vault is yours.** One encrypted file. You control it. Back it up however you want.
5. **Speed is a feature.** Every command should complete in < 200ms for typical workloads.
6. **Beautiful output.** A CLI tool can have taste. Every output line is intentional.
7. **Predictable behavior.** You should never be surprised by what envault does. Destructive operations always confirm.

---

## 2. Target Users

### Primary: Solo developer / indie hacker
- Has 10–50 personal projects
- Switches between machines (desktop, laptop, work machine)
- Uses git but may not push env files
- Values zero-friction tooling
- **Primary pain:** "I lost my `.env` files when I wiped my laptop"

### Secondary: Small team (2–8 people)
- Shares secrets over Slack / WhatsApp today
- Wants something better without adopting enterprise tooling
- **Primary pain:** "Onboarding a new dev means DMing them secrets for 30 minutes"

### Tertiary: Power developer / open-source contributor
- Maintains many repos across many organizations
- Contributes to projects with complex env setups
- **Primary pain:** "Every time I clone a new machine, I spend an hour recreating envs"

---

## 3. Core Concepts & Mental Model

### The Vault

A single file: `~/.envault/vault.age`

It is an age-encrypted JSON document. Inside it lives every secret from every project you've ever `push`ed. Think of it like a safety deposit box — one lock, everything inside organized by project.

### Projects

A project is an entity inside the vault. It has:
- An **identity** (derived from git remote, package.json, directory, etc.)
- A **display name** (human-friendly)
- One or more **environments** (default, staging, production, etc.)
- A **snapshot history** (last N pushes, not just the latest)

### Environments

Each project can have multiple environments. The default environment is `default`. You push and pull with `--env` to target a specific environment.

```
my-app/
  default/     ← .env
  staging/     ← .env.staging
  production/  ← .env.production
```

### Snapshots

Every `push` creates a new snapshot (timestamped). envault keeps the last 10 snapshots per environment by default (configurable). You can `rollback` to any of them.

### The Sync File

`~/.envault/vault.age` is just a file. You can:
- Push it to a private git repo
- Sync it with rclone to GDrive/S3/B2
- Copy it manually to a USB drive
- Email it to yourself (it's encrypted, it's safe)

---

## 4. Project Identity Resolution

This is the most important design decision in the tool. Since git is **recommended but not required**, envault uses a multi-step identity resolution chain.

### Resolution Chain (in order of priority)

```
Step 1: .envault file in cwd
        If a `.envault` file exists, read the project ID from it.
        This is the canonical, stable identifier.

Step 2: git remote URL
        Run: git remote get-url origin 2>/dev/null
        Normalize: strip .git suffix, lowercase, strip trailing slash
        Example: github.com/hariharen9/scync
        Reliability: Very high. Stable across machines.

Step 3: package.json "name" field
        Read: ./package.json → .name
        Prefix: "npm:<name>"
        Example: npm:scync-app
        Reliability: High for Node projects.

Step 4: go.mod module path
        Read: ./go.mod → first line → module path
        Prefix: "go:<module>"
        Example: go:github.com/hariharen9/envault
        Reliability: High for Go projects.

Step 5: Cargo.toml name
        Read: ./Cargo.toml → [package] name
        Prefix: "cargo:<name>"
        Example: cargo:my-cli
        Reliability: High for Rust projects.

Step 6: pyproject.toml / setup.cfg name
        Read: pyproject.toml → [project] name
        Prefix: "python:<name>"
        Reliability: High for Python projects.

Step 7: Directory path hash
        Take absolute path of cwd.
        SHA256 hash, take first 12 chars.
        Prefix: "dir:<hash>"
        Example: dir:3f9a1c2e8b4d
        Reliability: Works always. Not portable across machines.
        Warning: shown to user when this fallback is used.

Step 8: Manual alias
        User has run: envault alias <name>
        Writes a .envault file in cwd.
        This becomes Step 1 on next run.
```

### Normalization Rules

All resolved IDs go through normalization:
- Lowercase only
- Strip `https://` and `git@` prefixes
- Replace `:` with `/` (for SSH URLs: `git@github.com:user/repo` → `github.com/user/repo`)
- Strip `.git` suffix
- Strip trailing `/`

### The `.envault` file

When the user runs `envault alias <name>` or when any push/pull happens and the user confirms an auto-detected identity, a `.envault` file is written to cwd:

```
# envault project identity
# Do not edit manually. Commit this file to git.
id=github.com/hariharen9/my-project
name=My Project
```

This file **should be committed to git**. It makes identity 100% stable and portable. envault will suggest committing it if it detects an untracked `.envault` file in a git repo.

### Conflict Detection

If the vault already has a project with the same ID:
- Silent match → proceed
- If display names differ → show which one is stored, proceed

If directory hash is used (Step 7):
- Yellow warning: `⚠ Could not auto-detect project identity. Using directory hash. Run 'envault alias <name>' to set a stable name.`

---

## 5. Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                      envault CLI                         │
│                                                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐  │
│  │  cobra   │  │  TUI     │  │  output  │  │ hooks  │  │
│  │  cmds    │  │ (bubblet)│  │  render  │  │ mgr    │  │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └───┬────┘  │
│       └─────────────┴─────────────┘             │       │
│                      │                          │       │
│              ┌───────▼──────────┐               │       │
│              │   core engine    │◄──────────────┘       │
│              │                  │                        │
│              │  - vault r/w     │                        │
│              │  - identity res  │                        │
│              │  - env scanning  │                        │
│              │  - diffing       │                        │
│              │  - history mgmt  │                        │
│              └───────┬──────────┘                        │
│                      │                                   │
│         ┌────────────┴────────────┐                      │
│         │                         │                      │
│  ┌──────▼──────┐         ┌────────▼──────┐               │
│  │  age crypto │         │  sync backends│               │
│  │  (encrypt/  │         │               │               │
│  │   decrypt)  │         │  git / rclone │               │
│  └─────────────┘         │  / s3 / local │               │
│                           └───────────────┘               │
└──────────────────────────────────────────────────────────┘
              │
              ▼
    ~/.envault/
    ├── vault.age          ← encrypted vault store
    ├── config.toml        ← user preferences
    ├── identity.cache     ← resolved project IDs cache
    └── sync.lock          ← prevents concurrent sync
```

### Key Design Decisions

**Single vault file, not per-project files.** This means one thing to back up, one thing to sync, one place to lose. The tradeoff is that vault operations lock the whole file, but since envault is a local CLI (not a daemon), this is never a problem in practice.

**In-memory decryption only.** The vault is decrypted into memory during a command, operated on, then re-encrypted and written back. The plaintext JSON never touches disk.

**Atomic writes.** Vault writes use a write-to-temp-then-rename pattern to prevent corruption on crash or interrupt.

**Age encryption, not GPG.** age is simpler, has better Go library support, and doesn't require a keyring daemon.

---

## 6. Vault Data Model

### Top-level structure (plaintext JSON, age-encrypted at rest)

```json
{
  "version": 2,
  "created_at": "2025-01-01T00:00:00Z",
  "updated_at": "2026-06-25T12:00:00Z",
  "projects": {
    "github.com/hariharen9/scync": {
      "id": "github.com/hariharen9/scync",
      "name": "Scync",
      "created_at": "2025-03-01T10:00:00Z",
      "updated_at": "2026-06-25T12:00:00Z",
      "tags": ["personal", "firebase"],
      "environments": {
        "default": {
          "files": [
            {
              "filename": ".env",
              "snapshots": [
                {
                  "id": "snap_01J4X...",
                  "pushed_at": "2026-06-25T12:00:00Z",
                  "pushed_by": "hariharen@macbook-pro",
                  "content": "VITE_API_KEY=...\nFIREBASE_PROJECT_ID=...",
                  "checksum": "sha256:abc123..."
                }
              ]
            },
            {
              "filename": ".env.local",
              "snapshots": [ ... ]
            }
          ]
        },
        "staging": {
          "files": [ ... ]
        },
        "production": {
          "files": [ ... ]
        }
      }
    }
  },
  "metadata": {
    "machine_id": "macbook-pro-hariharen",
    "envault_version": "1.2.0"
  }
}
```

### Snapshot ID generation

```
snap_<ulid>
```

ULID (Universally Unique Lexicographically Sortable Identifier) — sortable by time, no external dependency, 26 chars.

### Snapshot retention policy

Default: keep last **10 snapshots** per file per environment.
Configurable in `~/.envault/config.toml`:
```toml
[vault]
max_snapshots = 10
```

When pushing, if the snapshot count exceeds the limit, the oldest snapshots are pruned automatically (with a `--keep-history` flag to override).

### File content storage

File contents are stored as plaintext strings inside the JSON (which is itself age-encrypted). This means:
- Simple to implement
- Simple to diff
- No nested encryption complexity

A future v2 could chunk large files, but for `.env` files (typically < 10KB), this is never a concern.

---

## 7. Encryption Design

### Why age?

- **Modern:** Designed in 2019 by Filippo Valsorda (Go crypto lead at Google)
- **Simple:** No config files, no keyring daemon, no web of trust
- **Audited:** Formal security review completed
- **Go-native:** `filippo.io/age` is a first-class Go library
- **Composable:** Supports multiple recipients, SSH keys, hardware keys
- **Self-contained:** A single `.age` file contains everything needed for decryption

### Authentication options

envault supports three age identity types:

**1. Passphrase (default, recommended for solo use)**
```
envault init
→ Enter passphrase: ••••••••••••
→ Confirm passphrase: ••••••••••••
→ Vault created at ~/.envault/vault.age
```
Internally uses `age.NewScryptRecipient(passphrase)`.

**2. SSH key (recommended for machine-local use)**
```
envault init --ssh-key ~/.ssh/id_ed25519
```
Uses `age.ParseRecipient("ssh-ed25519 AAAA...")`.
No passphrase to remember. Key is the identity.

**3. age identity file (power user)**
```
envault init --identity ~/.age/key.txt
```
Standard age identity file. Can be backed up separately.

### Encryption flow

```
Push:
  1. Read ~/.envault/vault.age
  2. Decrypt to plaintext JSON (in memory only)
  3. Modify JSON (add snapshot, update timestamps)
  4. Serialize JSON to bytes
  5. age-encrypt bytes → new vault.age content
  6. Atomic write: write to vault.age.tmp, rename to vault.age

Pull:
  1. Read ~/.envault/vault.age
  2. Decrypt to plaintext JSON (in memory only)
  3. Extract relevant file contents
  4. Write .env files to disk
  5. Zero out in-memory plaintext buffer
```

### Passphrase caching (optional)

For UX: offer to cache the passphrase in the OS keychain for a session:
- macOS: Keychain via `github.com/zalando/go-keyring`
- Linux: libsecret / GNOME Keyring
- Windows: Windows Credential Manager

```toml
[auth]
cache_passphrase = true        # default: false
cache_duration = "8h"          # how long to cache
```

When cached, envault commands run without prompting for passphrase. On TTY detection failure (CI environment), disable caching automatically.

### Vault integrity

Every vault read verifies:
1. age decryption succeeds (authentication + integrity built into age)
2. JSON parses correctly
3. `version` field is a known version

On corruption, envault will:
1. Print a clear error with the corruption type
2. Suggest running `envault doctor`
3. Never silently overwrite a corrupt vault

---

## 8. Command Reference (Full)

### Global flags
```
--vault <path>        Override vault location (default: ~/.envault/vault.age)
--config <path>       Override config location (default: ~/.envault/config.toml)
--no-color            Disable color output
--json                Output machine-readable JSON (for scripting)
--quiet               Suppress all output except errors
--verbose             Show debug information
```

---

### `envault init`

Initialize a new vault.

```
envault init [flags]

Flags:
  --passphrase          Use passphrase authentication (default)
  --ssh-key <path>      Use SSH key for authentication
  --identity <path>     Use age identity file
  --vault <path>        Create vault at custom location
  --force               Overwrite existing vault (DANGEROUS, requires confirmation)
```

**Flow:**
```
$ envault init

  ███████╗███╗  ██╗██╗   ██╗ █████╗ ██╗   ██╗██╗  ████████╗
  ██╔════╝████╗ ██║██║   ██║██╔══██╗██║   ██║██║  ╚══██╔══╝
  █████╗  ██╔██╗██║╚██╗ ██╔╝███████║██║   ██║██║     ██║
  ██╔══╝  ██║╚████║ ╚████╔╝ ██╔══██║██║   ██║██║     ██║
  ███████╗██║ ╚███║  ╚██╔╝  ██║  ██║╚██████╔╝███████╗██║
  ╚══════╝╚═╝  ╚══╝   ╚═╝   ╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝

  Your secrets. Every project. One command.

  Choose authentication method:
  ❯ Passphrase    — memorable, portable
    SSH key       — ~/.ssh/id_ed25519
    age identity  — advanced

  Enter passphrase: ••••••••••
  Confirm:          ••••••••••

  ✓ Vault created at ~/.envault/vault.age
  ✓ Config written to ~/.envault/config.toml

  Next: cd into any project and run envault push
```

---

### `envault push`

Encrypt and store `.env*` files from the current directory.

```
envault push [flags]

Flags:
  --env <name>          Target environment (default: "default")
  --files <glob>        Custom file pattern (default: ".env*")
  --message <msg>       Snapshot message / label
  --alias <name>        Set project alias (overrides auto-detection)
  --dry-run             Show what would be pushed, without doing it
  --force               Push even if local matches vault (skip unchanged check)
```

**Flow:**
```
$ envault push

  ↑ envault push
  Project:  Scync  (github.com/hariharen9/scync)
  Env:      default

  Files found:
    .env          (1.2 KB)
    .env.local    (0.4 KB)

  2 files → vault  [snapshot snap_01J4X2...]

  ✓ Pushed in 42ms
```

**If no `.env` files found:**
```
  ✗ No .env files found in current directory.
    Looked for: .env, .env.*, .env.local

  You can specify files explicitly:
    envault push --files ".env.custom"
```

**If project not in vault yet (first push):**
```
  New project detected.
  Identity: github.com/hariharen9/scync
  Name:     Scync  (edit? [y/N])

  ✓ Project registered and pushed.
  Tip: commit .envault to git for stable identity across machines.
```

**Unchanged detection:**
```
  ↑ envault push
  ✓ No changes since last push. (Use --force to push anyway)
```

---

### `envault pull`

Restore `.env*` files from the vault into the current directory.

```
envault pull [flags]

Flags:
  --env <name>          Target environment (default: "default")
  --snapshot <id>       Pull a specific snapshot (for rollback)
  --dry-run             Show what would be written, without writing
  --overwrite           Overwrite existing local files without prompting
  --merge               Merge vault values into existing local file (vault wins on conflict)
```

**Flow (files don't exist locally):**
```
$ envault pull

  ↓ envault pull
  Project:  Scync  (github.com/hariharen9/scync)
  Env:      default
  Snapshot: snap_01J4X2... (pushed 2 hours ago)

  Writing:
    .env          ✓
    .env.local    ✓

  ✓ Pulled in 38ms
```

**Flow (files exist locally, would overwrite):**
```
  ↓ envault pull
  Project: Scync

  .env exists locally and differs from vault.

  Local is newer: 2026-06-24 (modified 3h ago)
  Vault is:       2026-06-23 (pushed 1 day ago)

  Options:
  ❯ Overwrite local with vault version
    Keep local (abort)
    Show diff first

  → (user selects "Show diff first")
  → (diff is shown)
  → Overwrite? [y/N]
```

---

### `envault list` (aliases: `ls`)

Show all vaulted projects.

```
envault list [flags]

Flags:
  --env <name>          Filter by environment
  --tag <tag>           Filter by tag
  --json                Machine-readable output
```

**Output (TUI table):**
```
  envault — 7 projects

  PROJECT                       ENV       FILES    LAST PUSH          SIZE
  ─────────────────────────────────────────────────────────────────────────
  Scync                         default   2        2 hours ago        1.6 KB
  ├── github.com/hariharen9/scync
  VantaBLACK                    default   1        3 days ago         0.8 KB
  ├── github.com/hariharen9/vantablack
  Luna                          default   2        1 week ago         2.1 KB
  ├── github.com/hariharen9/luna
  PULS                          default   1        2 weeks ago        0.5 KB
  ├── dir:3f9a1c2e8b4d  ⚠ no git identity
  SpendWiser                    default   3        1 month ago        3.2 KB
  ├── github.com/hariharen9/spendwiser
                                staging   3        1 month ago        3.2 KB
                                prod      3        3 months ago       3.2 KB
  peg_this                      default   1        2 months ago       0.3 KB
  ├── github.com/hariharen9/peg_this
  hh                            default   1        never pushed       —
  ├── github.com/hariharen9/hh

  Vault size: 18.4 KB (encrypted)  ·  Last sync: 2 hours ago
```

---

### `envault status`

Show status for the current project.

```
envault status [flags]

Flags:
  --env <name>          Target environment
```

**Output:**
```
$ envault status

  Project:   Scync
  Identity:  github.com/hariharen9/scync  ✓ stable
  Vault:     ~/.envault/vault.age

  ENVIRONMENT    FILES    LAST PUSH          SNAPSHOTS    STATUS
  ──────────────────────────────────────────────────────────────
  default        2        2 hours ago        8            ✓ in sync
  staging        2        3 days ago         3            ✓ in sync
  production     2        1 week ago         2            ✓ in sync

  Local .env:        ✓ matches vault
  Local .env.local:  ⚠ modified since last push  (3 keys changed)

  Run 'envault diff' to see changes.
  Run 'envault push' to update vault.
```

---

### `envault diff`

Show diff between local `.env` files and the latest vault snapshot.

```
envault diff [flags]

Flags:
  --env <name>            Target environment
  --snapshot <id>         Diff against a specific snapshot
  --file <filename>       Diff a specific file only
  --keys-only             Show only changed key names, not values
  --no-redact             Show actual values (hidden by default)
```

**Output:**
```
$ envault diff

  Diffing: Scync / default

  .env  (3 changes)
  ──────────────────────────────────
  + VITE_NEW_FEATURE_FLAG=true         added
  ~ FIREBASE_PROJECT_ID=••••••         changed  (use --no-redact to show)
  - OLD_API_KEY                        removed

  .env.local  (no changes)

  Run 'envault push' to save these changes.
```

**Values are redacted by default.** Showing values requires explicit `--no-redact` flag. This is a security UX decision — diffs run in terminals which may be shared/recorded.

---

### `envault history`

Show snapshot history for the current project.

```
envault history [flags]

Flags:
  --env <name>            Target environment
  --file <filename>       Show history for specific file
  --limit <n>             Number of snapshots to show (default: 10)
```

**Output:**
```
$ envault history

  History: Scync / default / .env

  ID              PUSHED AT              MACHINE               FILES    MESSAGE
  ──────────────────────────────────────────────────────────────────────────────
  snap_01J4X2...  2026-06-25 12:00  hariharen@macbook    2        —
  snap_01J3Y1...  2026-06-23 09:30  hariharen@macbook    2        "added stripe key"
  snap_01J2Z0...  2026-06-20 18:15  hariharen@thinkpad   2        —
  snap_01J1W9...  2026-06-15 11:00  hariharen@macbook    2        —
  ...

  Use 'envault rollback <snapshot-id>' to restore a previous version.
```

---

### `envault rollback`

Restore `.env` files from a previous snapshot.

```
envault rollback [snapshot-id] [flags]

Flags:
  --env <name>            Target environment
  --file <filename>       Rollback specific file only
  --dry-run               Show what would change
```

**Flow (no snapshot ID given — interactive):**
```
$ envault rollback

  Select snapshot to restore:

  ❯ snap_01J4X2...  2026-06-25 12:00  (2 files, current)
    snap_01J3Y1...  2026-06-23 09:30  (2 files)  "added stripe key"
    snap_01J2Z0...  2026-06-20 18:15  (2 files)
    snap_01J1W9...  2026-06-15 11:00  (2 files)

  (Use ↑/↓ arrows, Enter to select, Esc to cancel)
```

---

### `envault restore`

**The hero command.** Restore all projects at once — for machine migration.

```
envault restore [flags]

Flags:
  --all                   Restore all projects without prompting
  --into <dir>            Restore projects into a specific base directory
  --env <name>            Only restore a specific environment
  --dry-run               Show what would be restored
```

**Flow:**
```
$ envault restore

  envault restore — 7 projects in vault

  This will restore .env files for projects that exist on this machine.
  envault will scan your home directory for matching projects.

  Scanning... found 5 of 7 projects.

  PROJECT          LOCATION                        STATUS
  ──────────────────────────────────────────────────────────────────
  Scync            ~/projects/scync                ✓ found, .env missing
  VantaBLACK       ~/projects/vantablack           ✓ found, .env missing
  Luna             ~/projects/luna                 ✓ found, .env exists (older)
  SpendWiser       ~/projects/spendwiser           ✓ found, .env missing
  peg_this         ~/projects/peg_this             ✓ found, .env exists (matches)
  PULS             (not found on this machine)     — skip
  hh               (not found on this machine)     — skip

  Restore 4 projects? [Y/n]

  Restoring...
  ✓ Scync            .env, .env.local
  ✓ VantaBLACK       .env
  ✓ Luna             .env, .env.local  (overwrote older version)
  ✓ SpendWiser       .env, .env.staging, .env.production

  Done. 4 projects restored in 280ms.
```

This is the demo that goes viral. New machine setup goes from 2 hours to 1 command.

---

### `envault run`

Inject secrets as environment variables at runtime — no `.env` file written to disk.

```
envault run [flags] -- <command>

Flags:
  --env <name>            Target environment (default: "default")
  --project <id>          Specify project (default: auto-detect)
  --overlay               Layer on top of existing environment (default: true)
  --no-overlay            Replace environment entirely
```

**Usage:**
```bash
envault run -- npm run dev
envault run --env staging -- node server.js
envault run --env production -- ./migrate.sh
```

**Flow:**
```
$ envault run -- npm run dev

  ✓ Injecting 12 secrets (Scync / default) → npm run dev

  > scync@1.0.0 dev
  > vite
  ...
```

Secrets never touch disk. They are injected directly into the child process environment via `os.Environ()` + modifications before `exec.Command`.

---

### `envault sync`

Manage sync with a remote backend.

```
envault sync <subcommand> [flags]

Subcommands:
  setup         Configure a sync backend
  push          Push vault to remote
  pull          Pull vault from remote
  status        Show sync status
  remove        Remove sync configuration
```

**`envault sync setup`:**
```
$ envault sync setup

  Choose sync backend:
  ❯ Private Git repository  — recommended
    rclone remote            — for GDrive, S3, Dropbox, B2, etc.
    Custom path              — USB drive, NAS, any local path
    S3-compatible            — direct S3/R2/MinIO integration

  → Git repository selected

  Repository URL: https://github.com/hariharen9/envault-sync
  Branch: main  (default)
  Path in repo: vault.age  (default)

  ✓ Sync configured.
  Run 'envault sync push' to upload your vault.
```

**`envault sync push`:**
```
$ envault sync push

  ↑ Syncing vault to github.com/hariharen9/envault-sync...

  ✓ Pushed in 1.2s  (18.4 KB)
  Commit: "envault: update 2026-06-25T12:00:00Z"
```

**`envault sync pull`:**
```
$ envault sync pull

  ↓ Pulling vault from github.com/hariharen9/envault-sync...

  Local vault:  2026-06-24 (yesterday)
  Remote vault: 2026-06-25 (today, newer)

  Pull and replace local vault? [Y/n]

  ✓ Pulled in 0.9s
```

---

### `envault import`

Import secrets from various formats.

```
envault import [source] [flags]

Flags:
  --env <name>            Target environment
  --format <fmt>          Input format: env (default), json, yaml, dotenvx
  --project <id>          Override project identity
```

**Sources:**
```bash
envault import .env.backup                  # import from file
envault import < secrets.env               # stdin
envault import --format json secrets.json  # JSON format
cat .env | envault import                  # pipe
```

---

### `envault export`

Export secrets to various formats.

```
envault export [flags]

Flags:
  --env <name>            Target environment
  --format <fmt>          Output format: env (default), json, yaml, shell
  --file <filename>       Export specific file only
  --no-redact             Show values (default: redacted)
  --output <path>         Write to file instead of stdout
```

**Usage:**
```bash
envault export                             # stdout, .env format
envault export --format json               # JSON to stdout
envault export --output .env.backup        # write to file
envault export | pbcopy                   # macOS clipboard
```

---

### `envault alias`

Set or view the project alias for the current directory.

```
envault alias [name] [flags]

Flags:
  --remove                Remove alias
```

```bash
envault alias                 # show current identity
envault alias "My Project"    # set alias, writes .envault file
envault alias --remove        # remove .envault file
```

---

### `envault add`

Add or update a single key-value pair without editing the file directly.

```
envault add KEY=VALUE [flags]

Flags:
  --env <name>            Target environment
  --file <filename>       Target specific file (default: .env)
  --push                  Immediately push to vault after adding
```

```bash
envault add STRIPE_KEY=sk_test_abc123
envault add DATABASE_URL="postgres://localhost/mydb" --push
```

---

### `envault get`

Get the value of a single key.

```
envault get KEY [flags]

Flags:
  --env <name>            Target environment
  --file <filename>       Source file
  --no-redact             Show actual value (default: shown as-is from vault)
```

```bash
envault get DATABASE_URL          # prints value
envault get DATABASE_URL | pbcopy # pipe to clipboard
```

---

### `envault edit`

Open `.env` file in `$EDITOR`, re-encrypt on save.

```
envault edit [flags]

Flags:
  --env <name>            Target environment
  --file <filename>       File to edit (default: .env)
  --push                  Push to vault immediately after saving
```

**Flow:**
```
$ envault edit

  Opening .env in vim...
  (user edits and saves)

  Changes detected:
    + NEW_KEY=value
    ~ CHANGED_KEY

  Push to vault now? [Y/n]
  ✓ Pushed.
```

---

### `envault tag`

Tag a project for organization.

```
envault tag <add|remove|list> [tag] [flags]

Flags:
  --project <id>          Override project identity
```

```bash
envault tag add firebase
envault tag add personal
envault tag list
envault tag remove old-project
```

---

### `envault share`

Share vault contents with another person using their public key.

```
envault share [flags]

Flags:
  --key <path>            Recipient's age public key or SSH public key
  --project <id>          Share specific project only
  --env <name>            Share specific environment only
  --output <path>         Output file (default: stdout)
```

```bash
# Share a project with a teammate
envault share --key teammate.pub --project github.com/org/repo > shared.age

# Teammate receives:
envault import shared.age
```

This uses age's multi-recipient encryption: the shared file is encrypted for the recipient's key only.

---

### `envault doctor`

Diagnose vault health and configuration.

```
envault doctor
```

**Output:**
```
$ envault doctor

  envault doctor

  Vault
  ─────────────────────────────────────────────
  ✓ Vault file exists at ~/.envault/vault.age
  ✓ Vault decrypts successfully
  ✓ Vault schema version: 2 (current)
  ✓ 7 projects, 42 files, 156 snapshots
  ✓ No corrupt snapshots found

  Configuration
  ─────────────────────────────────────────────
  ✓ Config at ~/.envault/config.toml
  ✓ All config values valid

  Sync
  ─────────────────────────────────────────────
  ✓ Sync configured: git → github.com/hariharen9/envault-sync
  ⚠ Last sync: 3 days ago  (consider running 'envault sync push')

  Git hooks
  ─────────────────────────────────────────────
  ✓ Hooks installed: 0 repos

  Authentication
  ─────────────────────────────────────────────
  ✓ Passphrase authentication
  ✓ Keychain cache active (expires in 6h)

  Overall: ✓ Healthy  (1 warning)
```

---

### `envault gc`

Garbage collect: prune old snapshots beyond retention limit.

```
envault gc [flags]

Flags:
  --dry-run               Show what would be pruned
  --keep <n>              Override max snapshots to keep
```

---

### `envault version`

```
$ envault version
envault 1.2.0 (go1.23.0, darwin/arm64)
Build: 2026-06-25T10:00:00Z
Vault: v2 schema
```

---

## 9. TUI Design System

envault uses Bubble Tea + Lipgloss for all interactive elements. The design is intentional: clean, dark-first, developer-native.

### Color Palette

```go
const (
  // Base
  ColorBackground  = "#0D1117"  // near-black (GitHub dark bg)
  ColorSurface     = "#161B22"  // elevated surface
  ColorBorder      = "#30363D"  // subtle border

  // Text
  ColorTextPrimary  = "#E6EDF3"  // primary text
  ColorTextMuted    = "#8B949E"  // secondary/muted text
  ColorTextFaint    = "#484F58"  // very muted, timestamps

  // Accent
  ColorAccent       = "#58A6FF"  // brand blue (links, highlights)
  ColorAccentGreen  = "#3FB950"  // success
  ColorAccentYellow = "#D29922"  // warning
  ColorAccentRed    = "#F85149"  // error/danger

  // Special
  ColorSecret       = "#6E40C9"  // purple — used for encrypted/secret values
  ColorEnv          = "#39D353"  // bright green — used for env names
)
```

### Typography in terminal

```
Display:  Bold + Accent color   → project names, headings
Body:     Normal + TextPrimary  → content
Muted:    Normal + TextMuted    → timestamps, meta
Faint:    Normal + TextFaint    → separators, hints
Code:     Italic + AccentGreen  → key names, file names
```

### Iconography (Unicode, no special font needed)

```
✓   success / in-sync
✗   error / failed
⚠   warning
↑   push
↓   pull
→   action / pointer
◈   vault / secret
·   separator
─   horizontal rule
│   vertical rule
❯   selection cursor (interactive)
```

### Spinner (during async operations)

```go
// Cycle through: ⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏
// With label: "  ⠹ Encrypting vault..."
```

### Interactive prompts

All interactive prompts (confirmations, selections, text input) use Bubble Tea models:

- **Confirm:** `[Y/n]` — default highlighted, Enter to confirm
- **Select:** Arrow keys + Enter, Esc to cancel
- **Text input:** Inline, with placeholder text
- **File select:** Tree-style file browser (for import/export)

### Non-TTY mode

When stdout is not a TTY (piped, CI, scripted):
- All colors disabled automatically
- Spinners disabled
- Interactive prompts abort with a clear error message
- `--json` flag available for structured output

---

## 10. UX Flows & Interaction Design

### First-time user flow

```
1. brew install envault  (or curl | sh)
2. envault init          ← one interactive setup
3. cd ~/projects/myapp
4. envault push          ← first push, auto-detects project
5. envault list          ← see all projects
```

Total time to first push: < 2 minutes.

### New machine flow

```
1. Install envault
2. envault sync pull     ← pull vault from configured remote
   (or: copy vault.age manually, envault init --vault ~/Downloads/vault.age)
3. envault restore       ← scans machine, restores all found projects
```

Total time to restore all projects: < 5 minutes.

### Daily workflow

```
# Working on a project:
envault status          ← check if local .env matches vault
envault push            ← after changing .env
envault pull            ← when switching branches that need different vars

# Occasionally:
envault sync push       ← sync to remote backup
```

### Team onboarding flow

```
# Team lead:
envault share --key teammate.pub --project org/repo --env staging > secrets.age

# Teammate:
envault init
envault import secrets.age
envault pull
```

### Escape hatches

Every complex operation has an escape:
- `Ctrl+C` during interactive prompts: always safe, never partial writes
- `--dry-run` on every mutating command
- `envault rollback` after a bad push
- `vault.age` is always a single file you can copy/restore manually

---

## 11. Sync Backends

### Backend interface (Go)

```go
type SyncBackend interface {
    Name() string
    Push(vaultPath string) error
    Pull(vaultPath string) error
    Status() (SyncStatus, error)
    Configure(config map[string]string) error
}
```

### Built-in backends

#### 1. Git backend (recommended)

Commits `vault.age` to a private Git repository.

```toml
[sync]
backend = "git"
repo = "https://github.com/hariharen9/envault-sync"
branch = "main"
path = "vault.age"
commit_message = "envault: update {timestamp}"
```

**Implementation:**
- Uses `go-git` library (pure Go, no system git required)
- Pulls before pushing (prevents conflicts)
- Creates a single-file commit
- Supports SSH and HTTPS auth (reads from system git credential manager)

#### 2. rclone backend

Delegates to `rclone` (must be installed separately).

```toml
[sync]
backend = "rclone"
remote = "gdrive"
path = "envault/vault.age"
```

Supports any rclone remote: Google Drive, S3, Dropbox, B2, Box, OneDrive, SFTP, etc.

**Implementation:**
- Calls `rclone copyto vault.age gdrive:envault/vault.age`
- Checks `rclone` binary exists, clear error if not
- Captures rclone output for error reporting

#### 3. S3-compatible backend (built-in)

Direct S3/R2/MinIO without rclone.

```toml
[sync]
backend = "s3"
bucket = "my-envault-backup"
key = "vault.age"
region = "us-east-1"
endpoint = ""  # leave empty for AWS, set for R2/MinIO
```

Uses AWS SDK Go v2. Credentials from standard AWS environment/config.

#### 4. Local/custom path backend

For USB drives, NAS mounts, or any local path.

```toml
[sync]
backend = "local"
path = "/Volumes/MyUSB/envault/vault.age"
```

Simply copies the file with atomic write.

### Auto-sync

```toml
[sync]
auto_sync = true          # auto-push after every envault push
auto_sync_delay = "5m"    # debounce: wait 5 minutes before auto-push
```

When `auto_sync = true`, a background goroutine watches for vault changes and syncs after the debounce delay.

---

## 12. Configuration System

### Location: `~/.envault/config.toml`

```toml
# envault configuration
# Generated by envault init

[vault]
path = "~/.envault/vault.age"   # vault file location
max_snapshots = 10               # snapshots to keep per file per env
scan_patterns = [                # file patterns to scan for push
  ".env",
  ".env.*",
  ".env.local",
  ".env.*.local"
]
exclude_patterns = [             # patterns to never push
  ".env.example",
  ".env.sample",
  ".env.test"
]

[auth]
method = "passphrase"            # passphrase | ssh | identity
ssh_key = ""                     # path to SSH key (if method = ssh)
identity_file = ""               # path to age identity file
cache_passphrase = false         # cache in OS keychain
cache_duration = "8h"

[ui]
color = true                     # enable color output
spinner = true                   # enable spinner animations
confirm_destructive = true       # always confirm destructive ops
date_format = "relative"         # relative | absolute | iso8601

[sync]
backend = ""                     # empty = no sync configured
auto_sync = false
auto_sync_delay = "5m"

[hooks]
auto_install = false             # auto-install git hooks in new repos
post_clone = false               # run envault pull after git clone
```

### Environment variable overrides

All config values can be overridden with environment variables:

```bash
ENVAULT_VAULT_PATH=~/custom/vault.age envault push
ENVAULT_NO_COLOR=1 envault list
ENVAULT_ENV=staging envault push
```

---

## 13. Git Hooks Integration

### Opt-in hooks (never automatic without consent)

**Install hooks for current repo:**
```bash
envault hooks install
```

Writes to `.git/hooks/`:

**`post-checkout`** hook (runs after `git checkout`, `git switch`):
```bash
#!/bin/sh
# envault: auto-pull on branch switch
envault pull --quiet 2>/dev/null || true
```

**`post-clone`** hook — implemented as a global git template:
```bash
# To enable post-clone auto-pull globally:
envault hooks install --global
```

Adds envault to `~/.git-template/hooks/post-checkout`.

### Shell integration (optional)

Add to `.zshrc` / `.bashrc` for `cd`-based auto-status:

```bash
# envault shell integration
# Add to ~/.zshrc after installing envault
eval "$(envault shell-init zsh)"
```

This installs a `cd` wrapper that runs `envault status --quiet` when entering a directory with a `.envault` file. Displays a one-line summary:

```
$ cd ~/projects/scync
  ◈ envault: .env out of sync  (run 'envault push')
```

---

## 14. Multi-Environment Support

### Environment naming

Environments are free-form strings. Common conventions:

```
default       # .env (when --env not specified)
local         # .env.local
staging       # .env.staging
production    # .env.production
test          # .env.test
ci            # for CI/CD environments
```

### Auto-detection of environment from filename

When pushing, envault auto-maps filenames to environments:

```
.env              → default
.env.local        → local (or default, configurable)
.env.staging      → staging
.env.production   → production
.env.test         → test
```

This mapping is configurable:

```toml
[env_mapping]
".env" = "default"
".env.local" = "local"
".env.*" = "auto"      # auto = strip .env. prefix
```

### Pushing multiple environments at once

```bash
envault push                    # pushes .env → default
envault push --env staging      # pushes .env.staging → staging
envault push --all-envs         # pushes all detected files to their environments
```

### Environment promotion

```bash
# Copy staging env to production
envault promote --from staging --to production
# Shows diff, asks confirmation, copies snapshot
```

---

## 15. Team & Sharing Features

### Share workflow (age multi-recipient)

```bash
# Export a single project for a teammate
envault share \
  --key ~/.ssh/teammate_ed25519.pub \
  --project github.com/org/myapp \
  --env staging \
  --output teammate-secrets.age

# Teammate imports it
envault import teammate-secrets.age
```

The shared file is a standalone age-encrypted file containing only the secrets for the specified project/env. It cannot decrypt the sender's vault.

### Team vault sync (stretch goal, v2)

A shared vault mode where multiple team members can push/pull from a shared Git repository. Each member has their own age key, and the vault is encrypted for all registered recipients.

```bash
# Setup shared vault
envault team init --repo https://github.com/org/team-vault

# Add a team member
envault team add --key teammate.pub --name "Priya"

# Now when you push, the vault is encrypted for all team members
envault push

# Teammate pulls
envault sync pull
envault pull
```

---

## 16. Error Handling & Recovery

### Error message design

Every error message follows this structure:
1. **What happened** (concise, specific)
2. **Why it happened** (if non-obvious)
3. **What to do** (actionable next step)

```
✗ Could not decrypt vault.

  The passphrase you entered is incorrect.

  Try: envault init --force to reset (WARNING: destroys existing vault)
  Or:  Check if you're using the right vault file (--vault flag)
```

```
✗ No .env files found in /home/hariharen/projects/myapp

  envault scans for: .env, .env.*, .env.local
  None were found in the current directory.

  To push a specific file:  envault push --files ".env.custom"
  To check what's found:    envault push --dry-run
```

### Vault corruption recovery

```bash
envault doctor         # diagnose the issue

# If vault is corrupt:
envault repair         # attempt automatic repair (removes corrupt snapshots)
envault restore --from-sync  # pull clean vault from sync remote
```

### Atomic operations guarantee

All vault writes follow:
1. Write to `vault.age.tmp`
2. Verify the write (decrypt and check)
3. `rename vault.age.tmp vault.age` (atomic on all POSIX systems)

If envault crashes during step 1 or 2, `vault.age` is untouched. If it crashes during step 3, the OS guarantees atomicity. The original vault is never in an inconsistent state.

### Backup before destructive operations

Before any operation that modifies the vault significantly (push with `--force`, rollback, gc), envault creates an automatic backup:

```
~/.envault/vault.age.bak  (overwritten each time, last-good backup)
```

---

## 17. Security Model

### Threat model

**Protected against:**
- Vault file theft (encrypted at rest with age)
- Transit interception (vault sync uses HTTPS/SSH)
- Accidental git commit (vault.age is binary, not easily readable; `.env` files are not modified)
- Key logging during passphrase entry (standard terminal echo suppression)
- Memory dumps (in-memory plaintext is zeroed after use)

**Not protected against:**
- Attacker with physical machine access who also knows the passphrase
- Malware running as the same user (inherent to any local secret storage)
- Passphrase brute force (mitigated by scrypt KDF in age)

### What envault never does

- **Never phones home.** No analytics, no telemetry, no update checks that send data.
- **Never writes plaintext to disk.** Decrypted content exists only in memory.
- **Never modifies `.env` files in place without prompting** (except `--overwrite` flag).
- **Never adds `.env` files to git.** envault only manages its own vault file.

### Audit log (optional)

```toml
[security]
audit_log = true
audit_log_path = "~/.envault/audit.log"
```

When enabled, logs: timestamp, command, project, environment, machine ID. Does **not** log secret values.

---

## 18. Performance Targets

| Operation | Target | Notes |
|---|---|---|
| `envault push` (typical) | < 100ms | 2 files, 50 keys each |
| `envault pull` (typical) | < 80ms | |
| `envault list` (7 projects) | < 150ms | Includes vault decrypt |
| `envault status` | < 80ms | |
| `envault restore` (5 projects) | < 500ms | Excluding sync pull |
| `envault sync push` (git) | < 3s | Network dependent |
| Binary size | < 15MB | Single static binary |
| Memory usage | < 30MB | Peak during vault ops |
| Startup time | < 20ms | |

### Optimization strategies

- **Lazy vault decryption:** Only decrypt what's needed for the current command
- **Identity cache:** Cache resolved project IDs to skip git subprocess calls
- **Compressed vault:** Gzip compress JSON before age encryption (for large vaults)

---

## 19. Go Project Structure

```
envault/
├── cmd/
│   └── envault/
│       └── main.go                  ← entrypoint, cobra root command
├── internal/
│   ├── vault/
│   │   ├── vault.go                 ← Vault struct, open/save/close
│   │   ├── vault_test.go
│   │   ├── snapshot.go              ← Snapshot CRUD
│   │   ├── project.go               ← Project CRUD
│   │   └── migrate.go               ← Schema migration v1→v2→...
│   ├── crypto/
│   │   ├── age.go                   ← age encrypt/decrypt wrappers
│   │   ├── age_test.go
│   │   ├── passphrase.go            ← passphrase derivation
│   │   └── keychain.go              ← OS keychain integration
│   ├── identity/
│   │   ├── resolver.go              ← Project identity resolution chain
│   │   ├── resolver_test.go
│   │   ├── git.go                   ← git remote detection
│   │   ├── pkgjson.go               ← package.json parser
│   │   ├── gomod.go                 ← go.mod parser
│   │   └── manifest.go              ← .envault file r/w
│   ├── env/
│   │   ├── scanner.go               ← .env file discovery
│   │   ├── parser.go                ← .env file parser/writer
│   │   ├── diff.go                  ← diff between two env maps
│   │   └── redact.go                ← value redaction logic
│   ├── sync/
│   │   ├── backend.go               ← SyncBackend interface
│   │   ├── git.go                   ← Git sync backend
│   │   ├── rclone.go                ← rclone sync backend
│   │   ├── s3.go                    ← S3 sync backend
│   │   └── local.go                 ← Local path sync backend
│   ├── hooks/
│   │   ├── hooks.go                 ← Git hooks install/remove
│   │   └── shell.go                 ← Shell integration (cd wrapper)
│   ├── config/
│   │   ├── config.go                ← Config struct, load/save
│   │   └── defaults.go              ← Default config values
│   ├── tui/
│   │   ├── styles.go                ← Lipgloss styles, color palette
│   │   ├── spinner.go               ← Bubbletea spinner model
│   │   ├── confirm.go               ← Confirmation prompt model
│   │   ├── select.go                ← Selection list model
│   │   ├── table.go                 ← Table renderer
│   │   └── input.go                 ← Text input model
│   └── output/
│       ├── printer.go               ← Formatted output helpers
│       ├── json.go                  ← JSON output mode
│       └── color.go                 ← Color detection, NO_COLOR support
├── commands/
│   ├── init.go
│   ├── push.go
│   ├── pull.go
│   ├── list.go
│   ├── status.go
│   ├── diff.go
│   ├── history.go
│   ├── rollback.go
│   ├── restore.go
│   ├── run.go
│   ├── sync.go
│   ├── import.go
│   ├── export.go
│   ├── alias.go
│   ├── add.go
│   ├── get.go
│   ├── edit.go
│   ├── tag.go
│   ├── share.go
│   ├── hooks.go
│   ├── doctor.go
│   ├── gc.go
│   └── version.go
├── go.mod
├── go.sum
├── Makefile
├── .goreleaser.yaml
├── .github/
│   └── workflows/
│       ├── ci.yml                   ← test + lint on PR
│       └── release.yml              ← goreleaser on tag push
├── README.md
├── SECURITY.md
├── CONTRIBUTING.md
└── docs/
    ├── getting-started.md
    ├── commands.md
    ├── sync-backends.md
    └── team-usage.md
```

---

## 20. Dependency Manifest

### Core dependencies

```
filippo.io/age                      ← encryption (pure Go, no CGO)
github.com/spf13/cobra              ← CLI framework
github.com/spf13/viper              ← config management
github.com/BurntSushi/toml          ← TOML config parsing
github.com/oklog/ulid/v2            ← ULID for snapshot IDs
github.com/charmbracelet/bubbletea  ← TUI framework
github.com/charmbracelet/lipgloss   ← TUI styling
github.com/charmbracelet/bubbles    ← TUI components (spinner, input, list)
github.com/go-git/go-git/v5        ← Git operations (pure Go)
github.com/zalando/go-keyring       ← OS keychain (passphrase cache)
```

### Optional / sync backends

```
github.com/aws/aws-sdk-go-v2       ← S3 backend (imported conditionally)
```

### Development dependencies

```
github.com/stretchr/testify         ← test assertions
github.com/sebdah/goldie            ← golden file tests (CLI output)
```

### Zero CGO guarantee

All dependencies are pure Go or have pure-Go fallbacks. The binary compiles with `CGO_ENABLED=0` for all platforms. Exception: `go-keyring` on Linux requires libsecret — document this, provide a `--no-keyring` build tag.

---

## 21. CLI Output Design

### Output levels

```
QUIET (--quiet):    errors only, no decorations
NORMAL (default):   status + result + key metrics
VERBOSE (--verbose): all of the above + internal state
JSON (--json):      structured JSON, machine-readable
```

### JSON output schema

```json
{
  "command": "push",
  "success": true,
  "project": {
    "id": "github.com/hariharen9/scync",
    "name": "Scync"
  },
  "environment": "default",
  "snapshot_id": "snap_01J4X2...",
  "files": [
    { "name": ".env", "keys": 12, "size_bytes": 1240 },
    { "name": ".env.local", "keys": 4, "size_bytes": 380 }
  ],
  "duration_ms": 42,
  "error": null
}
```

### Exit codes

```
0   success
1   general error
2   vault not found / not initialized
3   authentication failure
4   project not found in vault
5   no .env files found
6   sync failure
10  user cancelled (Ctrl+C, answered No to confirmation)
```

---

## 22. Installation & Distribution

### Primary: Homebrew (macOS + Linux)

```bash
brew install hariharen9/tap/envault
```

Setup: create a `hariharen9/homebrew-tap` repository with formula.

### Secondary: Shell installer (universal)

```bash
curl -fsSL https://get.envault.dev/install.sh | sh
```

Detects OS + arch, downloads correct binary from GitHub Releases, installs to `/usr/local/bin`.

### Go install

```bash
go install github.com/hariharen9/envault@latest
```

### Download from GitHub Releases

Built with goreleaser. Releases for:
- `darwin/amd64`, `darwin/arm64`
- `linux/amd64`, `linux/arm64`
- `windows/amd64`

Each release includes:
- Binary (gzip compressed)
- `envault_checksums.txt` (SHA256)
- `envault_Linux_x86_64.tar.gz` etc.

### Windows support

First-class support. The tool works identically on Windows:
- No POSIX-only system calls
- Keychain uses Windows Credential Manager
- Paths use `os.UserHomeDir()`, not hardcoded `/home/`

### Auto-update (optional, opt-in)

```bash
envault update          # check for and install latest version
```

Or rely on `brew upgrade` / re-running the install script.

---

## 23. Testing Strategy

### Unit tests

Every `internal/` package has corresponding `_test.go` files.

Key test areas:
- `crypto/`: encrypt → decrypt roundtrip, key derivation
- `identity/`: all 8 resolution steps, normalization rules, conflict detection
- `env/`: parser handles edge cases (quotes, comments, multiline values, UTF-8)
- `vault/`: CRUD operations, snapshot retention, atomic writes
- `sync/`: each backend (mocked network calls)

### Integration tests

```
testdata/
  fixtures/
    project-with-git/     ← git repo fixture
    project-no-git/       ← plain directory
    project-node/         ← has package.json
    project-go/           ← has go.mod
```

Test each command end-to-end against a temp vault file.

### Golden file tests

CLI output is tested against golden files using `goldie`. This ensures output formatting never regresses silently.

```
testdata/golden/
  push_basic.golden
  list_7projects.golden
  diff_3changes.golden
  ...
```

### Fuzz testing

Fuzz the env file parser and the vault JSON parser to catch edge cases.

### CI pipeline

```yaml
# .github/workflows/ci.yml
- lint with golangci-lint
- test with race detector: go test -race ./...
- build all platforms: GOOS=darwin/linux/windows + GOARCH=amd64/arm64
- check CGO_ENABLED=0 builds succeed
- run golden file tests
```

---

## 24. Phased Roadmap

### Phase 1: MVP (v0.1) — "It works for me"

**Goal:** Solve the original problem. Works for a solo developer on a single machine.

**Commands:** `init`, `push`, `pull`, `list`, `status`, `version`
**Identity:** git remote + directory hash fallback
**Encryption:** passphrase only
**Sync:** none (manual vault.age copying)
**Environments:** default only

**Target: 2–3 weekends**

---

### Phase 2: Core (v0.5) — "Daily driver"

**Goal:** Full command set. Multiple environments. SSH key auth. Basic sync.

**Adds:** `diff`, `history`, `rollback`, `run`, `import`, `export`, `alias`, `doctor`
**Identity:** full 8-step resolution chain
**Encryption:** SSH key + age identity file
**Sync:** git backend
**Environments:** full multi-env support
**TUI:** full Bubble Tea interactive prompts

**Target: 4–6 weekends from Phase 1**

---

### Phase 3: Polish (v1.0) — "Staple tool"

**Goal:** The tool you tell everyone about.

**Adds:** `restore`, `sync` (rclone + S3 backends), `add`, `get`, `edit`, `tag`, `gc`, `share`
**Auth:** passphrase caching via OS keychain
**Hooks:** git hooks + shell integration
**Auto-sync:** background sync watcher
**Distribution:** Homebrew tap, install script, goreleaser pipeline
**Docs:** full documentation site

**Target: 3–4 weekends from Phase 2**

---

### Phase 4: Social (v1.5) — "Team tool"

**Goal:** Small teams use this together.

**Adds:** `team` commands, shared vault mode, `promote` (env to env)
**Share:** age multi-recipient sharing workflow
**Audit log:** optional local audit trail

---

### Phase 5: Ecosystem (v2.0) — "Platform"

**Goal:** Integration with the wider dev ecosystem.

**Adds:**
- VS Code extension: shows vault status in status bar, quick push/pull
- GitHub Action: `envault/action` — decrypt secrets in CI without Doppler
- Docker integration: `envault run --docker` — inject into container env
- 1Password / Bitwarden bridge: pull from password manager into vault
- Web dashboard (optional, local only): `envault serve` → localhost UI

---

## 25. Open Source & Community Strategy

### Licensing

**MIT License.** Maximum adoption. No restrictions on commercial use.

### Repository setup

```
github.com/hariharen9/envault

Topics: dotenv, secrets, cli, developer-tools, encryption, go, devtools

Description: "Your secrets. Every project. One command."
```

### README badges (v1.0)

```
Go Version | Build Status | License | Homebrew | Latest Release | Stars
```

### Launch strategy

**HackerNews:** "Show HN: envault – offline-first encrypted .env manager for all your projects"
- Lead with the `restore` demo: "I wiped my laptop, ran one command, all my `.env` files came back"
- Show the animated terminal demo (built with VHS / asciinema)

**Dev.to / Hashnode post:** "I built envault because I was tired of losing my .env files"

**Reddit:** r/golang, r/devops, r/webdev

**Twitter/X:** GIF of the `restore` command. That's the hook.

### VHS demo script

```bash
# vhs demo.tape
Type "envault restore"
Enter
Sleep 500ms
# ... show all projects being found and restored
```

### Contribution guidelines

- Issues: feature requests via Discussion, bugs via Issues
- PRs: need tests for new commands, golden files for output changes
- New sync backends: implement `SyncBackend` interface, add to `envault sync setup` menu

---

## 26. README Draft

```markdown
# envault

> Your secrets. Every project. One command.

envault is an offline-first, encrypted vault for your `.env` files — across every project, on every machine.

## The problem

You have 20 projects. Each has `.env` files. They're in `.gitignore` (as they should be). 
One day you lose your laptop, or wipe it, or set up a new machine.

Those `.env` files? Gone.

## The solution

envault maintains an encrypted cross-project vault on your machine, optionally synced 
to any backend you control (a private git repo, Google Drive, S3, whatever you use).

When you need those secrets back:

$ envault restore
  ✓ Scync            .env, .env.local
  ✓ VantaBLACK       .env
  ✓ SpendWiser       .env, .env.staging, .env.production
  ✓ peg_this         .env

  4 projects restored in 280ms.

## Install

brew install hariharen9/tap/envault
# or
curl -fsSL https://get.envault.dev/install.sh | sh

## Quick start

envault init             # one-time setup
cd ~/projects/myapp
envault push             # encrypt and store .env files
envault pull             # restore .env files on any machine

## Features

- Offline-first — no network required for push/pull
- Git-optional — works with or without git
- Single encrypted file — one vault.age to back up
- Cross-project — all your projects, one vault
- Multi-environment — default, staging, production, etc.
- Version history — rollback to any previous snapshot
- Machine migration — restore all projects at once
- Runtime injection — inject secrets without writing to disk
- Team sharing — share secrets via age public keys

## Comparison

|                    | envault | dotenvx | Doppler | Infisical |
|--------------------|---------|---------|---------|-----------|
| Offline-first      | ✓       | ✓       | ✗       | partial   |
| Cross-project      | ✓       | ✗       | ✓       | ✓         |
| No server required | ✓       | ✓       | ✗       | ✗ (self)  |
| Git-optional       | ✓       | ✗       | ✓       | ✓         |
| Machine migration  | ✓       | ✗       | ✗       | ✗         |
| Single binary      | ✓       | ✗       | ✓       | ✗         |
| Open source        | ✓       | ✓       | ✗       | ✓         |
| Free forever       | ✓       | ✓       | partial | partial   |
```

---

## 27. Edge Cases & Known Limitations

### Edge cases to handle

**`.env` files with special characters:**
- Values with `=` signs: `KEY=value=with=equals` → parse correctly
- Multiline values: `KEY="line1\nline2"` → preserve exactly
- Values with `#` (inline comments): `KEY=value # comment` → configurable behavior
- Unicode keys/values → UTF-8 throughout, no ASCII assumption
- Empty values: `KEY=` → store as empty string, not omit
- Quoted values: `KEY='value'` or `KEY="value"` → strip quotes on parse, preserve on write

**Large vaults:**
- 100+ projects, 1000+ snapshots → test performance, enable vault GC
- Single very large `.env` file (> 1MB) → warn user (unusual for `.env`)

**Symlinks:**
- `.env` is a symlink → follow it, push the target content
- Vault directory is a symlink → support, use `filepath.EvalSymlinks`

**Git repos with no remote:**
- Fall through to next identity resolution step
- No error, just use package.json or directory hash

**Multiple git remotes:**
- Use `origin` first, then first alphabetically
- Configurable: `[identity] git_remote = "upstream"`

**Monorepos:**
- Each subdirectory with a `.env` file can be its own project
- Or: push from monorepo root with `--files "packages/**/.env"`

**Concurrent envault processes:**
- File lock on `vault.age` during write operations
- Use `github.com/gofrs/flock` for cross-platform file locking

### Known limitations (document openly)

- The vault passphrase is the single point of failure. If you forget it and have no sync backup, secrets are unrecoverable. **Back up your vault.**
- envault does not prevent you from losing your SSH key if using SSH key auth.
- The `restore` command can only find projects that are checked out on the current machine. Projects not present on disk are skipped.
- Vault file grows over time. Run `envault gc` periodically.

---

## 28. Comparison Table (Final)

| Feature | **envault** | dotenvx | git-crypt | SecretEnv | Doppler | Infisical |
|---|---|---|---|---|---|---|
| **Cross-project vault** | ✓ | ✗ | ✗ | ✗ | ✓ | ✓ |
| **Offline-first** | ✓ | ✓ | ✓ | ✓ | ✗ | partial |
| **No server** | ✓ | ✓ | ✓ | ✓ | ✗ | ✗ (self-host) |
| **Git-optional** | ✓ | ✗ | ✗ | ✗ | ✓ | ✓ |
| **Machine migration** | ✓ | ✗ | ✗ | ✗ | ✗ | ✗ |
| **Single binary** | ✓ | ✗ (Node) | ✗ (C++) | ✗ | ✓ | ✗ |
| **Version history** | ✓ | ✗ | via git | ✗ | ✓ | ✓ |
| **Rollback** | ✓ | ✗ | via git | ✗ | ✓ | ✓ |
| **Runtime injection** | ✓ | ✓ | ✗ | ✗ | ✓ | ✓ |
| **Team sharing** | v1.5 | ✓ | ✓ | ✓ | ✓ | ✓ |
| **Multi-environment** | ✓ | ✓ | partial | partial | ✓ | ✓ |
| **Modern encryption** | age | secp256k1 | AES-256 | HPKE | AES-GCM | AES-256 |
| **Free forever** | ✓ | ✓ | ✓ | ✓ | partial | partial |
| **Open source** | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ |
| **Pluggable sync** | ✓ | ✗ | ✗ | ✗ | N/A | N/A |

---

## 29. Future Vision (v3+)

### envault as a platform

- **envault Hub:** Optional hosted sync (like GitHub for your vault). Free for personal, paid for teams. You own your encryption keys, we own the storage.
- **Browser extension:** Detect `.env` variable names on GitHub issues/PRs and warn about exposure
- **IDE plugins:** VS Code, JetBrains — show vault status, push/pull without leaving editor
- **GitHub Action:** `uses: hariharen9/envault-action@v1` — inject secrets into CI from your vault
- **Mobile app:** iOS/Android companion — view and copy individual secret values on the go

### envault as infrastructure

The vault format (age-encrypted JSON) is designed to be **stable and open**. Third parties can build on it:
- Write your own sync backend implementing the interface
- Import envault secrets into other tools
- The format is self-describing and has version migration built in

---

## 30. Appendix: Sample Vault JSON Schema

```json
{
  "version": 2,
  "created_at": "2025-01-01T00:00:00Z",
  "updated_at": "2026-06-25T12:34:56Z",
  "metadata": {
    "machine_id": "hariharen-macbook-pro",
    "envault_version": "1.0.0",
    "os": "darwin",
    "arch": "arm64"
  },
  "projects": {
    "github.com/hariharen9/scync": {
      "id": "github.com/hariharen9/scync",
      "name": "Scync",
      "created_at": "2025-03-01T10:00:00Z",
      "updated_at": "2026-06-25T12:34:56Z",
      "tags": ["personal", "firebase", "typescript"],
      "environments": {
        "default": {
          "files": [
            {
              "filename": ".env",
              "snapshots": [
                {
                  "id": "01JCHK2N3P4Q5R6S7T8U9V0W1X",
                  "pushed_at": "2026-06-25T12:34:56Z",
                  "pushed_by": "hariharen@macbook-pro",
                  "message": "",
                  "content": "VITE_API_BASE_URL=https://api.scync.app\nFIREBASE_API_KEY=AIzaSy...\nFIREBASE_AUTH_DOMAIN=scync-app.firebaseapp.com\n",
                  "key_count": 12,
                  "checksum": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
                },
                {
                  "id": "01JCHJ1M2N3P4Q5R6S7T8U9V0W",
                  "pushed_at": "2026-06-23T09:30:00Z",
                  "pushed_by": "hariharen@macbook-pro",
                  "message": "added stripe key",
                  "content": "VITE_API_BASE_URL=https://api.scync.app\nFIREBASE_API_KEY=AIzaSy...\n",
                  "key_count": 11,
                  "checksum": "sha256:abc123..."
                }
              ]
            },
            {
              "filename": ".env.local",
              "snapshots": [
                {
                  "id": "01JCHK2N3P4Q5R6S7T8U9V0W1Y",
                  "pushed_at": "2026-06-25T12:34:56Z",
                  "pushed_by": "hariharen@macbook-pro",
                  "message": "",
                  "content": "VITE_USE_EMULATOR=true\nFIREBASE_EMULATOR_HOST=localhost:9099\n",
                  "key_count": 4,
                  "checksum": "sha256:def456..."
                }
              ]
            }
          ]
        },
        "staging": {
          "files": [
            {
              "filename": ".env.staging",
              "snapshots": [ ]
            }
          ]
        }
      }
    }
  }
}
```

---

*envault master spec v1.0 — built to become a staple dev tool.*
*"Your secrets. Every project. One command."*
