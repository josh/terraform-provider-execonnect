# AGENTS.md

Terraform provider for exe.dev connection endpoints, driven through the execonnect daemon's control socket. Single `main` package; the only dependency is terraform-plugin-framework.

Before committing:

- `go fmt ./...`
- `go vet ./...`

Keep comments concise. Only add them when they clarify non-obvious logic.
