# Contributing to homescout

Contributions are welcome. This document explains how to get started and submit changes.

## Getting started

1. Clone the repo: `git clone https://github.com/nick-neely/homescout.git`
2. Build: `make build` (produces `bin/homescout`)
3. Run tests: `make test`

See [README.md](README.md) for requirements (Go 1.21+, Linux recommended) and configuration.

## Conventions

- **Code style**: Use `gofmt`; tabs for indentation. See [AGENTS.md](AGENTS.md) for project structure and conventions.
- **Commits**: Prefer clear, concise messages.
- **Scope**: Keep changes focused. For larger features, open an issue first to discuss.

## Reporting bugs or suggesting features

When you [open an issue](https://github.com/nick-neely/homescout/issues/new/choose), use the **Bug report** or **Feature request** template so we have the right context.

## Submitting changes

1. Fork the repository and create a branch from `main`.
2. Make your changes; run `make test` and `make build`.
3. Open a pull request against `main`. The PR template will be pre-filled — complete the description and checklist.
4. Ensure CI (if enabled) passes.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
