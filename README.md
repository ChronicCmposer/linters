# linters

Precompiled static lint tools and reusable Bazel lint rule definitions,
distributed as per-language, per-architecture release archives.

This repository is a release/dev-only Bazel workspace. Consumers do not depend
on it as a Bazel module; they fetch the built archives and load the
`rules/<lang>/{lint,discover}.bzl` definitions from the extracted archive.

## Layout

- `rules/<lang>/{lint.bzl,discover.bzl}` — lint rule constructors and target
  discovery repository rules. Tools and runners are passed as explicit labels
  and must be single files (`tool = ...`, `runner = ...`).
- `rules/arch_transition.bzl` — `musl_binary` build transition for per-arch
  release binaries.
- `rules/build_info.bzl`, `rules/publish.bzl`, `rules/publish.go` — build
  provenance and local release staging rules.
- `c/`, `rust/`, `starlark/` — tool sources, unit tests, and source-build
  targets.
- `third_party/` — per-dependency pinned tool-only dependencies
  (`starlark-go`, `llvm-clang`, `ra_ap_rustc_lexer` and its transitive Rust
  crates).
- `release/` — `pkg_tar` archive rules and the shipped per-language root
  `BUILD.bazel` templates.
- `tools/workspace_status/` — stamped git provenance emitter.
- `tools/build_info/` — `BUILD-INFO.txt` writer.

## Consumer pin schema and load labels

Consumers pin each archive in a JSON file (for example
`third_party/linters/pin_rust_x86_64.json`) with these required fields:

```json
{
  "name": "linters_rust_x86_64",
  "language": "rust",
  "arch": "x86_64",
  "version": "0.1.1",
  "url": "https://<release-host>/linters-rust-linux-x86_64-v0.1.1.tar.gz",
  "sha256": "<64 lowercase hex digits>",
  "strip_prefix": "linters-rust-linux-x86_64"
}
```

- `name` must match the repository-extension tag name
  (`linters_<language>_<arch>`).
- `language` is one of `c`, `rust`, `starlark`; `arch` is one of `x86_64`,
  `aarch64`.
- `url` must be `https://` or a local `file:///` staging URL; its basename
  must be `linters-<language>-linux-<arch>-v<version>.tar.gz`.
- `strip_prefix` must be `linters-<language>-linux-<arch>`.
- The extension used by consumers lives in
  `<consumer>/third_party/linters/linters-module-extension.bzl` and is wired
  through `MODULE.bazel` with `use_extension` / `linters.archive(...)` /
  `use_repo(...)`. Local `file:///` pins are a temporary offline staging
  mechanism and must be replaced with verified published URLs when a release
  is published.

Each archive contains a top-level directory
`linters-<language>-linux-<arch>/` and, beneath it:

- `BUILD.bazel`, `BUILD-INFO.txt`
- `bin/<tool>` executables (mode `0755`): `c_no_comments_tool` + `gate_runner`
  for C, `rust_no_comments_tool` + `gate_runner` for Rust, and
  `no_comments_tool` + `no_sh` + `lint_test_runner` for Starlark
- `rules/<language>/{lint.bzl,discover.bzl}`

The archives do **not** ship per-subdirectory `BUILD.bazel` files under
`rules/<language>/`. Load the shipped `.bzl` files from the archive's root
package, not as a subpackage:

```starlark
load("@linters_rust_x86_64//:rules/rust/lint.bzl", "no_comments_test")
load("@linters_rust_x86_64//:rules/rust/discover.bzl", "rust_targets_repo")
```

Do **not** use the invalid subpackage form
`@linters_rust_x86_64//rules/rust:lint.bzl` — there is no `rules/rust/BUILD.bazel`
in the archive. Example consumer configuration:

```starlark
linters = use_extension("//third_party/linters:linters-module-extension.bzl", "linters")
linters.archive(name = "linters_rust_x86_64", pin = "//third_party/linters:pin_rust_x86_64.json")
use_repo(linters, "linters_rust_x86_64")
```

## Build and test

Bootstrap once after checkout (the workspace status binary is built from
source):

```sh
bazel build --workspace_status_command=/bin/true //tools/workspace_status:workspace_status
```

Run the unit tests and self-lint gates under each release platform:

```sh
bazel test --config=aarch64 //c/... //rust/... //starlark/... //third_party/... //tools/...
bazel test --config=x86_64 //c/... //rust/... //starlark/... //third_party/... //tools/...
```

Build the smoke binaries and release archives:

```sh
bazel build --config=aarch64 //toolchains:smoke_c //toolchains:smoke_rust //toolchains:smoke_go
bazel build --config=x86_64 //toolchains:smoke_c //toolchains:smoke_rust //toolchains:smoke_go
bazel build --config=release //release:release_tars
```

## Stamping and archive names

Bazel outputs have fixed, unversioned names with fixed internal prefixes:

- `bazel-bin/release/linters_<lang>_<arch>.tar.gz`
- top-level archive directory: `linters-<lang>-linux-<arch>/`
- `BUILD-INFO.txt` carries `GIT_TAG` and `GIT_COMMIT`. Normal builds use the
  placeholders `v0.0.0` / all-zero commit; `--config=release` validates a clean
  working tree plus an annotated `vX.Y.Z` tag pointing at `HEAD` and stamps the
  real tag and commit. Any docs/code commit changes `GIT_COMMIT`, so rebuild and
  restamp the archives after the final commit.

## Release history

- `v0.1.1` — patch release with refreshed docs/stamps; no tool behavior changes.
- `v0.1.0` — initial release.

## Release procedure and asset naming

1. Commit all changes. There is no version file to bump. Create/recreate an
   annotated tag `vX.Y.Z` on the final release commit (locally for verification;
   push only when authorized).
2. Build the release archives with the strict stamping preflight:
   ```sh
   bazel build --config=release //release:release_tars
   ```
3. Stage versioned copies plus SHA-256 sums (the script checks the annotated
   `vX.Y.Z` tag, clean tree, and each archive's `BUILD-INFO.txt` stamp; pass an
   output directory, default `dist/`):
   ```sh
   tools/release.sh dist
   ```
   Asset names are
   `linters-<lang>-linux-<arch>-v<version>.tar.gz` for
   `<lang>` in `c`, `rust`, `starlark` and `<arch>` in `x86_64`, `aarch64`.
4. Verify all six archives: names, fixed internal prefix, `BUILD.bazel`,
   `BUILD-INFO.txt` matching `GIT_TAG`/`GIT_COMMIT`,
   `rules/<lang>/{lint.bzl,discover.bzl}`, expected `bin/*` entries only,
   executable `0755` modes, static ELF linkage and correct architecture.
   Verify checksums with:
   ```sh
   sha256sum dist/linters-*.tar.gz
   ```
   Consumers must pin the printed SHA-256 values. Uploading/publishing release
   assets is an operator action outside this workspace; if no release channel is
   configured the local artifacts remain staged under `dist/` and consumer pins
   keep a clearly marked temporary `file:///` staging URL.
