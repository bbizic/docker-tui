#!/usr/bin/env bash
# Include the runtime dependencies' license texts in binary distributions.
set -euo pipefail
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/docker-tui |
  sort -u | while read -r module dir; do
    [ -n "$module" ] || continue
    printf '\n%s\n\n' "$module"
    cat "$dir"/LICENSE*
  done
printf '\nGo standard library\n\n'
root=$(go env GOROOT)
# Homebrew installs the license one directory above libexec.
if [ ! -f "$root/LICENSE" ]; then root="$root/.."; fi
cat "$root/LICENSE"
