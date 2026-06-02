# Contributing to Jarvis

Thank you for your interest! We welcome contributions of all kinds.

## Getting Started

1. Fork the repository.
2. Install dependencies: Go 1.26+, Rust/Cargo (latest), Node.js 20+.
3. Create a feature branch from `master`.
4. Make your changes.
5. Run the tests: `cd agent && go test ./... -v -count=1`.
6. Lint your code: `golangci-lint run` (or `golangci-lint run --fix`).

## Pull Request Process

- Keep changes focused. Split large features into multiple PRs.
- Write clear commit messages following [Conventional Commits](https://www.conventionalcommits.org/).
- Update or add tests for new functionality.
- Ensure CI passes (lint, vet, test, build).
- Update documentation (README, Go docs) if your change affects public interfaces.

## Code of Conduct

Be respectful and constructive. Harassment, trolling, and dismissive behavior will not be tolerated.

## Questions?

Open a [Discussion](https://github.com/Deepakraj889/jarvis/discussions) or an
[Issue](https://github.com/Deepakraj889/jarvis/issues).
