set shell := ["bash", "-euo", "pipefail", "-c"]

bin := "bin/npm-run-comp"
pkg := "./cmd/npm-run-comp"
dist := "dist"

[doc("List all recipes")]
default:
    @just --list --unsorted

[doc("Run every gate in order: vet, lint, test, smoke")]
check: vet lint test smoke

[doc("Static analysis of every package with go vet")]
vet:
    go vet ./...

[doc("Lint every package; settings live in .golangci.yml")]
lint:
    golangci-lint run

[doc("Format every Go source in place")]
fmt:
    golangci-lint fmt

[doc("Fail when a Go source is not formatted; what the pre-commit hook runs")]
fmt-check:
    golangci-lint fmt --diff

[doc("Run the test suite of every package, passing extra go test flags through")]
test *flags:
    go test {{flags}} ./...

[doc("Run the benchmarks")]
bench:
    go test -run '^$' -bench . -benchmem ./...

[doc("Build the completion engine into bin/, where the shim picks it up")]
build:
    go build -trimpath -ldflags='-s -w' -o {{bin}} {{pkg}}

[doc("Shim + engine smoke test against a scratch project")]
smoke: build
    zsh tests/run.zsh

[doc("Cross-compile the engine for one GOOS/GOARCH target, discarding the output")]
cross target:
    GOOS={{quote(parent_directory(target))}} GOARCH={{quote(file_name(target))}} CGO_ENABLED=0 go build -o /dev/null {{pkg}}

[doc("Build the Nix package with its tests")]
nix:
    nix build --print-build-logs .#default

[doc("Build every release asset with its checksum into dist/, named by the targets the shim downloads")]
dist:
    #!/usr/bin/env bash
    set -euo pipefail
    rm -rf {{dist}}
    mkdir -p {{dist}}/bin {{dist}}/sum
    while read -r goos goarch target; do
      asset="npm-run-comp-$target"
      GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "{{dist}}/bin/$asset" {{pkg}}
      (cd {{dist}}/bin && sha256sum "$asset" > "../sum/$asset.sha256")
    done <<'TARGETS'
    linux amd64 x86_64-unknown-linux-musl
    linux arm64 aarch64-unknown-linux-musl
    darwin arm64 aarch64-apple-darwin
    TARGETS
    test "$({{dist}}/bin/npm-run-comp-x86_64-unknown-linux-musl version)" = "$(<VERSION)"

[doc("Fail unless the tag names the version in VERSION")]
verify-tag tag:
    test {{quote(tag)}} = "v$(<VERSION)"

[doc("Run fmt-check before every commit (git hooksPath = .githooks)")]
install-hooks:
    git config core.hooksPath .githooks

[doc("Remove build outputs")]
clean:
    rm -rf bin {{dist}}

[doc("Show the version each release recipe would publish")]
release-preview:
    #!/usr/bin/env bash
    set -euo pipefail
    current=$(<VERSION)
    IFS=. read -r major minor patch <<<"$current"
    echo "Current: v$current"
    echo "  release-major: v$((major + 1)).0.0"
    echo "  release-minor: v${major}.$((minor + 1)).0"
    echo "  release-patch: v${major}.${minor}.$((patch + 1))"

_release bump:
    #!/usr/bin/env bash
    set -euo pipefail
    branch=$(git rev-parse --abbrev-ref HEAD)
    default=$(git rev-parse --abbrev-ref origin/HEAD | sed 's|^origin/||')
    if [ "$branch" != "$default" ]; then
        echo "not on the default branch '$default' (on '$branch')" >&2
        exit 1
    fi
    if [ -n "$(git status --porcelain)" ]; then
        echo "working tree is not clean" >&2
        exit 1
    fi
    just check
    IFS=. read -r major minor patch <VERSION
    case "{{bump}}" in
        major) next="$((major + 1)).0.0" ;;
        minor) next="${major}.$((minor + 1)).0" ;;
        patch) next="${major}.${minor}.$((patch + 1))" ;;
        *) echo "unknown bump kind: {{bump}}" >&2; exit 1 ;;
    esac
    echo "$next" > VERSION
    git add VERSION
    git commit -m "chore: bump to v${next}"
    git tag -a "v${next}" -m "v${next}"
    git push origin HEAD
    git push origin "v${next}"

[doc("Tag and push the next patch release")]
release-patch: (_release "patch")
[doc("Tag and push the next minor release")]
release-minor: (_release "minor")
[doc("Tag and push the next major release")]
release-major: (_release "major")
