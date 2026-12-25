<!-- markdownlint-disable MD033 -- centred header needs inline HTML -->
<h1 align="center">
  <img src=".github/logo.svg" width="72" alt="Rattlery"><br>
  seeds
</h1>

<p align="center">Rattle packages you can install with rtly, the Rattle package manager: encodings, hashes, parsers and data structures, proved and published to Rattlery.</p>

<p align="center">
  <a href="https://github.com/rattlery/seeds/actions/workflows/gate.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/rattlery/seeds/gate.yml?branch=main&style=flat&label=CI"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/badge/licence-Apache--2.0-blue?style=flat"></a>
  <a href="https://rattlery.dev"><img alt="rattlery.dev" src="https://img.shields.io/badge/rattlery.dev-open-15231D?style=flat"></a>
</p>

The first packages on [Rattlery](https://rattlery.dev), the registry for [Rattle](https://github.com/anthropics/rattle) and home of rtly, the package manager like pip, uv or cargo. They are written in Rattle and proved by its compiler. Beyond memory safety, every package has proved contracts about what it does, such as decoding giving back the encoded bytes or a checksum matching its standard. Each one is built and proved in GitHub Actions and published with the run's own identity. The hub's checker then re-proves every new version on its own builders and logs the verdict.

Thirty-seven packages cover encodings, hashes, checksums, parsers, identifiers and data structures: [base64](https://rattlery.dev/packages/github.com/rattlery/base64), [sha256](https://rattlery.dev/packages/github.com/rattlery/sha256), [json](https://rattlery.dev/packages/github.com/rattlery/json), [semver](https://rattlery.dev/packages/github.com/rattlery/semver), [uuid](https://rattlery.dev/packages/github.com/rattlery/uuid), [csv](https://rattlery.dev/packages/github.com/rattlery/csv), [ipv4](https://rattlery.dev/packages/github.com/rattlery/ipv4), [glob](https://rattlery.dev/packages/github.com/rattlery/glob) and more.

```sh
curl -fsSL https://rattlery.dev/install.sh | sh
rtly add github.com/rattlery/semver
rtly add github.com/rattlery/sha256
rtly add github.com/rattlery/json
```

Each package folder has its own README, source and proofs.

## Build from source

On x86-64 Linux, with Bazelisk and gcc installed, run this in the clone. The first build takes several minutes.

```sh
curl -fsSL https://rattlery.dev/install.sh | sh
rtly toolchain install --bazelrc user.bazelrc
bazel test //hex:all
```

[All packages](docs/packages.md) · [Why Rattlery](https://rattlery.dev/why) · [Install rtly](https://rattlery.dev/install) · [Security policy](.github/SECURITY.md)

Licensed under Apache-2.0.
