<!-- markdownlint-disable MD033 -- centred header needs inline HTML -->
<h1 align="center">
  <img src=".github/logo.svg" width="72" alt="Rattlery"><br>
  seeds
</h1>

<p align="center">Proved Rattle libraries to add as dependencies: encodings, hashes, parsers and data structures.</p>

<p align="center">
  <a href="https://github.com/rattlery/seeds/actions/workflows/gate.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/rattlery/seeds/gate.yml?branch=main&style=flat&label=CI"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/badge/licence-Apache--2.0-blue?style=flat"></a>
  <a href="https://rattlery.dev"><img alt="rattlery.dev" src="https://img.shields.io/badge/rattlery.dev-open-15231D?style=flat"></a>
</p>

Libraries for [Rattle](https://github.com/anthropics/rattle), Anthropic's programming language. Each has proved contracts on what it does, beyond memory safety.

| You need | Add it with | Proved |
| --- | --- | --- |
| SHA-256 | `rtly add github.com/rattlery/sha256` | FIPS 180-4 digest |
| JSON parser and printer | `rtly add github.com/rattlery/json` | Accepts only RFC 8259, string round trip, never panics |
| CSV | `rtly add github.com/rattlery/csv` | Round trip, RFC 4180 reading, never panics |
| Base64 | `rtly add github.com/rattlery/base64` | Round trip, strict RFC 4648, never panics |
| Hex | `rtly add github.com/rattlery/hex` | Round trip, strict decoding, never panics |
| UUID | `rtly add github.com/rattlery/uuid` | Text form and bit layout, never panics |
| Semantic versions | `rtly add github.com/rattlery/semver` | SemVer precedence, never panics |
| UTF-8 | `rtly add github.com/rattlery/utf8` | Exactly RFC 3629, never panics |
| CRC-32 | `rtly add github.com/rattlery/crc32` | Matches the CRC definition |
| URL parts | `rtly add github.com/rattlery/url-parts` | Accepted shape, rebuilds input, never panics |

[All 37 packages](docs/packages.md). With Bazel alone, add `common --registry=https://rattlery.dev/bcr` and `common --registry=https://bcr.bazel.build` to `.bazelrc`, and `bazel_dep(name = "rtly_rattlery_sha256", version = "0.3.2")` to `MODULE.bazel`. Bazel also needs to be told where Rattle is: see [Rattle Bazel dependencies](https://rattlery.dev/bazel).

[Rattlery](https://rattlery.dev) is an independent package registry for Rattle, and [rtly](https://rattlery.dev/install) is its package manager. Each version is built and proved in GitHub Actions and published with the run's own identity. Rattlery then proves new versions again on separate builders, and each package page shows the result. Each package folder has its own README, source and proofs.

## Build from source

On x86-64 Linux, with Bazelisk and gcc installed, run this in the clone. The first build takes several minutes.

```sh
curl -fsSL https://rattlery.dev/install.sh | sh
rtly toolchain install --bazelrc user.bazelrc
bazel test //hex:all
```

[Why Rattlery](https://rattlery.dev/why) · [Install rtly](https://rattlery.dev/install) · [Security policy](.github/SECURITY.md)

Licensed under Apache-2.0.
