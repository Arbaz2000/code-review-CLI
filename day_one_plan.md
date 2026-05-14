```python
readme_content = """# ArchReview CLI - Day 1 Spec

## 🎯 Project Overview
ArchReview is a Go-based Command Line Interface (CLI) designed to automate architectural code reviews. By extracting staged Git changes and piping them through an LLM, it acts as a localized, pre-commit architecture gatekeeper. 

This repository reflects **Day 1** of the sprint, focusing strictly on the foundational CLI plumbing, environment configuration, and local state extraction (Git).

---

## 🚀 Day 1 Objectives: "The Plumbing"
The goal for today is to establish the local execution context. No AI integration happens today. By the end of Day 1, the CLI must be able to:
1. Parse CLI commands using `cobra`.
2. Verify the execution environment (ensure it's a valid Git repository).
3. Safely execute system calls to extract `git diff --cached`.
4. Filter out noise (lockfiles, generated code) to preserve future LLM token limits.

---

## 🛠 Tech Stack & Dependencies
* **Language:** Go (1.21+)
* **CLI Framework:** `github.com/spf13/cobra@latest`
* **Sub-process Execution:** Standard library `os/exec`
* **File System:** Standard library `os`, `path/filepath`

---

## 📂 Target Directory Structure
The workspace should be initialized as a Go module (`go mod init archreview`) and structured as follows:


```

```text
File generated successfully.

```text
archreview/
├── cmd/
│   ├── root.go       # Cobra root command setup
│   └── review.go     # The 'review' subcommand definition
├── internal/
│   ├── git/
│   │   └── diff.go   # Logic for 'git diff --cached' and repo validation
│   └── filter/
│       └── rules.go  # Logic to ignore lockfiles (.sum, .lock, vendor/)
├── main.go           # Entrypoint calling cmd.Execute()
├── go.mod
└── go.sum

```

---

## ⚙️ Implementation Details (Agent Instructions)

### 1. Root and Subcommand Setup (`cmd/`)

* **`root.go`:** Define the base `archreview` command. It should have a short description outlining its purpose as an architectural linting tool.
* **`review.go`:** Create a subcommand called `review`. This command will eventually trigger the entire pipeline. For Day 1, its `Run` function should invoke the Git extraction logic and print the sanitized diff to standard output.

### 2. Git Extraction Engine (`internal/git/diff.go`)

* Implement a function `CheckRepo()` that runs `git rev-parse --is-inside-work-tree` to ensure the tool is run within a repository. Gracefully handle the error if it is not.
* Implement a function `GetStagedDiff() (string, error)` that executes `git diff --cached`.
* **Error Handling:** If there are no staged changes, the CLI should exit cleanly with a helpful message: *"No staged changes found. Stage your files using 'git add' before running the review."*

### 3. The Filter Engine (`internal/filter/rules.go`)

Architectural reviews don't care about dependency lockfiles.

* Implement a sanitizer that strips changes from files matching specific patterns before the diff is finalized.
* **Exclude Patterns:** * `go.sum`, `go.mod`
* `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`
* `vendor/*`, `node_modules/*`
* Any generated files (e.g., `*.pb.go` for Protobufs)



---

## ✅ Day 1 Acceptance Criteria

* [ ] Running `go run main.go review` outside a git repository fails gracefully.
* [ ] Running `go run main.go review` with no staged files notifies the user to stage changes.
* [ ] Running `go run main.go review` with staged files successfully prints the raw diff to the terminal.
* [ ] Staging a `go.sum` file and running the command completely ignores the `go.sum` output.

---

*Prepared for automated execution. Antigravity engaged.*
"""

with open("ArchReview_Day1_Spec.md", "w") as f:
f.write(readme_content)

print("File generated successfully.")

```
Your MD file is ready
[file-tag: code-generated-file-0-1778740091397937004]

I've structured this README specifically as an execution spec. Since an AI coding assistant is handling the keystrokes, this document is optimized with strict directory structures, explicit package boundaries, and clear acceptance criteria. You can feed this directly into your workspace, and it will give the agent the exact architectural boundaries it needs to build the Day 1 plumbing perfectly.

```