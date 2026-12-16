# linters

Precompiled static lint tools and reusable Bazel lint rule definitions,
distributed as per-language, per-architecture archives.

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

## Build and test

Bootstrap once after checkout (the workspace status binary is built from
source):

```sh
bazel build --workspace_status_command=/bin/true //tools/workspace_status:workspace_status
```

Run the unit tests and self-lint gates under each release platform:

```sh
bazel test --platforms=//platforms:linux_aarch64_musl //c/... //rust/... //starlark/... //third_party/... //tools/...
bazel test --platforms=//platforms:linux_x86_64_musl //c/... //rust/... //starlark/... //third_party/... //tools/...
```

Build the smoke binaries and release archives:

```sh
bazel build --platforms=//platforms:linux_aarch64_musl //toolchains:smoke_c //toolchains:smoke_rust //toolchains:smoke_go
bazel build --platforms=//platforms:linux_x86_64_musl //toolchains:smoke_c //toolchains:smoke_rust //toolchains:smoke_go
bazel build //release:release_tars
```

## Stamping and archive names

Bazel outputs have fixed, unversioned names with fixed internal prefixes:

- `bazel-bin/release/linters_<lang>_<arch>.tar.gz`
- top-level archive directory: `linters-<lang>-linux-<arch>/`
- `BUILD-INFO.txt` inside each archive carries `GIT_TAG` and `GIT_COMMIT`,
  stamped from the validated git tag by `--config=release`.

## Release procedure

1. Commit all changes. There is no version file to bump. Create an annotated
   tag `vX.Y.Z` on the commit to release (locally for verification; push only
   when authorized).
2. Build the release archives with the strict stamping preflight:
   ```sh
   bazel build --config=release //release:release_tars
   ```
3. For each fixed archive, validate the tag and copy it to the versioned asset
   name, then compute its SHA-256:
   ```sh
   version=$(git describe --tags --exact-match HEAD)
   for lang in c rust starlark; do
     for arch in x86_64 aarch64; do
       cp "bazel-bin/release/linters_${lang}_${arch}.tar.gz" \
         "linters-${lang}-linux-${arch}-${version}.tar.gz"
       sha256sum "linters-${lang}-linux-${arch}-${version}.tar.gz"
     done
   done
   ```
4. Verify archive contents, `0755` executable modes, `BUILD-INFO.txt`, and
   static linkage (`file`, `readelf -l`). Local staging can also be done with
   `bazel run //:publish`, which copies the fixed archives to `~/Downloads`.
   Uploading/publishing release assets is an operator action outside this
   workspace.
