# analyzer-conventional

[![Latest Release](https://img.shields.io/github/v/release/SemRels/analyzer-conventional?label=version&color=blue)](https://github.com/SemRels/analyzer-conventional/releases/latest)
[![CI](https://github.com/SemRels/analyzer-conventional/actions/workflows/ci.yml/badge.svg)](https://github.com/SemRels/analyzer-conventional/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/SemRels/analyzer-conventional)](LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/SemRels/analyzer-conventional/badge)](https://scorecard.dev/viewer/?uri=github.com/SemRels/analyzer-conventional)
[![REUSE status](https://api.reuse.software/badge/github.com/SemRels/analyzer-conventional)](https://api.reuse.software/info/github.com/SemRels/analyzer-conventional)

Determines the semantic version bump from Conventional Commit messages.

This plugin is distributed as the standalone Go binary
`semrel-plugin-analyzer-conventional`. Semrel executes the binary as a
subprocess, provides plugin configuration through `SEMREL_PLUGIN_*` environment
variables, provides release context through `SEMREL_*` environment variables,
reads standard output, and treats exit code `0` as success and any non-zero exit
code as failure. Install the binary in `~/.semrel/plugins/` or anywhere on your
`$PATH`.

## Installation

```sh
semrel plugin install @semrel/analyzer-conventional
```

This installs the binary from the registry and records its checksums in
`.semrel.lock`. See the [plugin documentation] for configuration, prerequisites,
and dry-run behavior.

### Binary

```bash
go install github.com/SemRels/analyzer-conventional/cmd/plugin@latest
```

### Docker

Pre-built, multi-platform images (linux/amd64, linux/arm64) are published to the
GitHub Container Registry on every release:

```bash
docker pull ghcr.io/semrels/analyzer-conventional:latest
```

Images are signed with [cosign](https://github.com/sigstore/cosign) and include
a full SBOM attestation. Verify the signature:

```bash
cosign verify ghcr.io/semrels/analyzer-conventional:latest \
  --certificate-identity-regexp 'https://github.com/SemRels/analyzer-conventional/.github/workflows/container.yml.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```


## Configuration

```yaml
plugins:
  - uses: "@semrel/analyzer-conventional"
    args:
      breaking_change_label: "BREAKING CHANGE"
      minor_types: "feat"
      patch_types: "fix,perf,refactor"
```

## Options

Every option can be set as an entry under `args` in `.semrel.yaml`. semrel
passes each entry to the plugin as the environment variable shown in the table,
so you can also set that variable directly (for example in your CI environment)
instead of using `args`.

| Argument | Environment variable | Required | Description | Default |
| --- | --- | --- | --- | --- |
| `breaking_change_label` | `SEMREL_PLUGIN_BREAKING_CHANGE_LABEL` | Optional | Label used to detect breaking changes in commit messages. | BREAKING CHANGE |
| `minor_types` | `SEMREL_PLUGIN_MINOR_TYPES` | Optional | Comma-separated commit types that trigger a minor release. | feat |
| `patch_types` | `SEMREL_PLUGIN_PATCH_TYPES` | Optional | Comma-separated commit types that trigger a patch release. | fix,perf,refactor |

## `SEMREL_*` release context used

| Variable | Description |
| --- | --- |
| `SEMREL_BUMP` | Calculated bump level such as major, minor, or patch. |

## Example behavior

The plugin reads commit history, classifies commits using Conventional Commit
rules, and emits the resulting bump decision for semrel to use.

### Breaking changes

Two forms trigger a **major** bump:

1. The `!` shorthand after type or scope (Conventional Commits v1.0.0 §11):

   ```
   feat!: remove deprecated authentication endpoint
   fix!: drop support for Node.js 14
   feat(api)!: rename /users to /accounts
   ```

2. A `BREAKING CHANGE:` footer in the commit body:

   ```
   feat: overhaul config

   BREAKING CHANGE: config schema changed
   ```

Both forms can appear together in the same commit.

## License

Apache-2.0

[plugin documentation]: https://www.semrel.io/plugins/analyzers/analyzer-conventional/
