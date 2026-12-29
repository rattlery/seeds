<!-- markdownlint-disable MD033 -- centred header needs inline HTML -->
<h1 align="center">
  <img src=".github/logo.svg" width="72" alt="Rattlery"><br>
  seeds
</h1>

<p align="center">Proved Rattle libraries to add as dependencies: encodings, hashes, parsers and data structures.</p>

<p align="center">
  <a href="https://github.com/rattlery/seeds/actions/workflows/gate.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/rattlery/seeds/gate.yml?branch=main&style=flat&label=CI"></a>
  <a href="https://github.com/rattlery/seeds/actions/workflows/codeql.yml"><img alt="CodeQL" src="https://img.shields.io/github/actions/workflow/status/rattlery/seeds/codeql.yml?branch=main&style=flat&label=CodeQL"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/rattlery/seeds"><img alt="OpenSSF Scorecard" src="https://img.shields.io/ossf-scorecard/github.com/rattlery/seeds?style=flat&label=OpenSSF%20Scorecard"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/badge/licence-Apache--2.0-blue?style=flat"></a>
</p>

Libraries for [Rattle](https://github.com/anthropics/rattle), Anthropic's programming language. Each has proved contracts on what it does, beyond memory safety. Install rtly, the package manager, on Linux or macOS. For Windows, see [Install rtly](https://rattlery.dev/install).

```sh
curl -fsSL https://rattlery.dev/install.sh | sh
```

| You need | Add it with | Proved |
| --- | --- | --- |
| [SHA-256](https://rattlery.dev/packages/github.com/rattlery/sha256) | `rtly add github.com/rattlery/sha256` | FIPS 180-4 digest |
| [JSON parser and printer](https://rattlery.dev/packages/github.com/rattlery/json) | `rtly add github.com/rattlery/json` | Accepts only RFC 8259, string round trip, never panics |
| [CSV](https://rattlery.dev/packages/github.com/rattlery/csv) | `rtly add github.com/rattlery/csv` | Round trip, RFC 4180 reading, never panics |
| [Base64](https://rattlery.dev/packages/github.com/rattlery/base64) | `rtly add github.com/rattlery/base64` | Round trip, strict RFC 4648, never panics |
| [Hex](https://rattlery.dev/packages/github.com/rattlery/hex) | `rtly add github.com/rattlery/hex` | Round trip, strict decoding, never panics |
| [UUID](https://rattlery.dev/packages/github.com/rattlery/uuid) | `rtly add github.com/rattlery/uuid` | Text form and bit layout, never panics |
| [Semantic versions](https://rattlery.dev/packages/github.com/rattlery/semver) | `rtly add github.com/rattlery/semver` | SemVer precedence, never panics |
| [UTF-8](https://rattlery.dev/packages/github.com/rattlery/utf8) | `rtly add github.com/rattlery/utf8` | Exactly RFC 3629, never panics |

[All 37 packages](docs/packages.md)

Do the contracts catch bugs? See our [planted bug test](planted-bugs/README.md), which you can repeat.

With Bazel alone, [tell it where Rattle is](https://rattlery.dev/bazel) and put this in `.bazelrc`:

```text
common --registry=https://rattlery.dev/bcr
common --registry=https://bcr.bazel.build
```

And this in `MODULE.bazel`:

```starlark
bazel_dep(name = "rtly_rattlery_sha256", version = "0.3.4")
```

[Rattlery](https://rattlery.dev) is an independent package registry for Rattle, and rtly is its package manager. Each version is built and proved in GitHub Actions and published with the run's own identity. Rattlery then proves new versions again on separate builders, and each package page shows the result. Each package folder has its own README, source and proofs. To share your own library, read [how to publish a Rattle package](https://rattlery.dev/guides/publish).

## Build from source

On x86-64 Linux, with rtly, Bazelisk and gcc installed, run this in the clone. The first build takes several minutes.

```sh
rtly toolchain install --bazelrc user.bazelrc
bazel test //hex:all
```

[Why Rattlery](https://rattlery.dev/why) · [Security policy](.github/SECURITY.md) · Licensed under Apache-2.0
