<!-- markdownlint-disable MD033 -- centred header needs inline HTML -->
<h1 align="center">
  <img src=".github/logo.svg" width="72" alt="Rattlery"><br>
  seeds
</h1>

<p align="center">Twelve starter Rattle packages, published to Rattlery from CI.</p>

<p align="center">
  <a href="https://github.com/rattlery/seeds/actions/workflows/gate.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/rattlery/seeds/gate.yml?branch=main&style=flat&label=CI"></a>
  <a href="LICENSE"><img alt="Licence" src="https://img.shields.io/badge/licence-Apache--2.0-blue?style=flat"></a>
  <a href="https://rattlery.dev"><img alt="rattlery.dev" src="https://img.shields.io/badge/rattlery.dev-open-15231D?style=flat"></a>
</p>

The first packages on [Rattlery](https://rattlery.dev), written in Rattle and proved by its compiler. Each one is built and proved in GitHub Actions and published with the run's own identity. The hub's checker then re-proves every new version on its own builders and logs the verdict.

| Package | What it does |
| --- | --- |
| [`rattlery/base64`](base64) | RFC 4648 encode and strict decode |
| [`rattlery/hex`](hex) | Hex encode and strict decode |
| [`rattlery/utf8`](utf8) | UTF-8 validation and decoding |
| [`rattlery/ascii`](ascii) | Case conversion and classification |
| [`rattlery/semver`](semver) | Semantic Versioning 2.0.0 |
| [`rattlery/uuid`](uuid) | Parse and format, v4 and v7 |
| [`rattlery/sha256`](sha256) | SHA-256, one-shot and incremental |
| [`rattlery/crc32`](crc32) | CRC-32 and CRC-32C |
| [`rattlery/json`](json) | Strict RFC 8259 parser and printer |
| [`rattlery/sorted-map`](sorted-map) | Sorted map on a sorted vector |
| [`rattlery/checked-math`](checked-math) | Checked integer helpers |
| [`rattlery/ring-buffer`](ring-buffer) | Fixed-capacity ring buffer |

```sh
rtly add rattlery/semver
```

Publish with the `seeds` workflow (Actions, Run workflow). `tools/mkpkg` packs one package into a canonical archive.

[Why Rattlery](https://rattlery.dev/why) · [Install rtly](https://rattlery.dev/install)

Licensed under Apache-2.0.
