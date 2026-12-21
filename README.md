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

The first packages on [Rattlery](https://rattlery.dev), the registry for [Rattle](https://github.com/anthropics/rattle) and home of rtly, the package manager like pip, uv or cargo. They are written in Rattle and proved by its compiler. Each one is built and proved in GitHub Actions and published with the run's own identity. The hub's checker then re-proves every new version on its own builders and logs the verdict.

| Package | What it does |
| --- | --- |
| [`rattlery/adler32`](adler32) | Adler-32 checksum, one-shot and incremental |
| [`rattlery/ascii`](ascii) | ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings |
| [`rattlery/base32`](base32) | RFC 4648 base32, padded and unpadded, with strict decoding |
| [`rattlery/base64`](base64) | RFC 4648 base64 and base64url, padded and unpadded, with strict decoding |
| [`rattlery/binary-heap`](binary-heap) | Min-heap priority queue with push, pop, peek and sorted drain |
| [`rattlery/bit-math`](bit-math) | Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs |
| [`rattlery/bitset`](bitset) | Fixed-length bit set with set algebra and ordered iteration of set bits |
| [`rattlery/case-convert`](case-convert) | Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case |
| [`rattlery/checked-math`](checked-math) | Checked integer helpers that never panic and return `Option` where they can fail |
| [`rattlery/crc16`](crc16) | CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants |
| [`rattlery/crc32`](crc32) | CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API |
| [`rattlery/csv`](csv) | RFC 4180 CSV parser and writer with quoted fields |
| [`rattlery/duration`](duration) | Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported |
| [`rattlery/fixed-point`](fixed-point) | Q16.16 fixed-point numbers with checked arithmetic that reports overflow |
| [`rattlery/fixed-vec`](fixed-vec) | Vector with a fixed capacity that hands the item back instead of growing |
| [`rattlery/fnv`](fnv) | FNV-1 and FNV-1a hashes in 32 and 64 bits, one-shot and incremental |
| [`rattlery/glob`](glob) | Shell-style glob matching with star, question mark, character classes and escapes |
| [`rattlery/hex`](hex) | Hex encoding in lower or upper case, with strict decoding |
| [`rattlery/human-size`](human-size) | Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported |
| [`rattlery/ini`](ini) | INI parser with sections, comments and lookups. Strict about malformed lines |
| [`rattlery/ipv4`](ipv4) | Strict IPv4 address and CIDR parsing, formatting and containment checks |
| [`rattlery/json`](json) | A strict RFC 8259 JSON parser and compact printer |
| [`rattlery/levenshtein`](levenshtein) | Levenshtein edit distance for strings, bytes and any slice of comparable items |
| [`rattlery/luhn`](luhn) | Luhn check digits: validate a number and compute or append its check digit |
| [`rattlery/murmur3`](murmur3) | MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters |
| [`rattlery/percent-encoding`](percent-encoding) | Percent-encode and strictly decode bytes for URL components and form data |
| [`rattlery/ring-buffer`](ring-buffer) | A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item |
| [`rattlery/semver`](semver) | Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching |
| [`rattlery/sha1`](sha1) | SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses |
| [`rattlery/sha256`](sha256) | SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher |
| [`rattlery/slug`](slug) | Turn titles into lower-case URL slugs, folding common Latin accents to ASCII |
| [`rattlery/sorted-map`](sorted-map) | A sorted map on a sorted vector with binary search |
| [`rattlery/union-find`](union-find) | Disjoint-set union with path compression and union by size |
| [`rattlery/url-parts`](url-parts) | Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together |
| [`rattlery/utf8`](utf8) | UTF-8 validation with error position, char counting, and lossless decode and encode |
| [`rattlery/uuid`](uuid) | UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes |
| [`rattlery/varint`](varint) | LEB128 varints for u64 and zigzag i64, with strict decoding |

Install [rtly](https://rattlery.dev/install), then add any of them:

```sh
curl -fsSL https://rattlery.dev/install.sh | sh
rtly add rattlery/semver
rtly add rattlery/sha256 rattlery/json
```

Publish with the `seeds` workflow (Actions, Run workflow). `tools/mkpkg` packs one package into a canonical archive.

[Why Rattlery](https://rattlery.dev/why) · [Install rtly](https://rattlery.dev/install)

Licensed under Apache-2.0.
