# Repository Guidelines

## Project Structure & Module Organization

This directory is currently an empty project workspace. No source code, tests, assets, or dependency manifests exist yet. When introducing the initial implementation, organize application code under `src/`, automated tests under `tests/`, and supporting documentation under `docs/`, unless the selected language favors a different layout. Add assets only when needed, and explain the chosen structure in `README.md`.

## Build, Test, and Development Commands

No build, test, or local development commands are configured. When selecting the toolchain, provide reproducible commands for dependency installation, local execution, building, and testing. Document the exact commands and required runtime versions in `README.md`. Keep command definitions in the toolchain’s standard manifest or task runner so contributors can run the same checks locally and in CI.

## Coding Style & Naming Conventions

Adopt the selected language’s standard formatter and linter, and commit their configuration with the first implementation. Use that formatter’s indentation rules consistently. Choose descriptive names, follow language conventions for files and identifiers, and group modules by responsibility. Keep configuration files and generated artifacts clearly separated from application code.

## Testing Guidelines

No testing framework or coverage threshold is established. Introduce a framework appropriate to the implementation language and document how to run the full suite and individual tests. Use descriptive test names that identify behavior and expected outcomes. Include regression tests with bug fixes, and keep routine tests independent of external services wherever practical.

## Commit & Pull Request Guidelines

This workspace has no Git history from which to infer commit conventions. Until a convention is established, use concise, imperative subjects such as `Add container list view`. Keep commits focused on one coherent change.

Pull requests should explain the problem, summarize the resulting behavior, link relevant issues, and list validation performed. Include terminal captures or screenshots for visible interface changes. Identify any setup requirements or checks that could not be run.
