# Packages

Every package here is published to [Rattlery](https://rattlery.dev) as `github.com/rattlery/<name>`. Add one with `rtly add github.com/rattlery/<name>`. To build them from a clone, see [Build from source](../README.md#build-from-source).

| Package | What it does |
| --- | --- |
| [`github.com/rattlery/adler32`](https://rattlery.dev/packages/github.com/rattlery/adler32) ([source](adler32)) | Adler-32 checksum, one-shot and incremental |
| [`github.com/rattlery/ascii`](https://rattlery.dev/packages/github.com/rattlery/ascii) ([source](ascii)) | ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings |
| [`github.com/rattlery/base32`](https://rattlery.dev/packages/github.com/rattlery/base32) ([source](base32)) | RFC 4648 base32, padded and unpadded, with strict decoding |
| [`github.com/rattlery/base64`](https://rattlery.dev/packages/github.com/rattlery/base64) ([source](base64)) | RFC 4648 base64 and base64url, padded and unpadded, with strict decoding |
| [`github.com/rattlery/binary-heap`](https://rattlery.dev/packages/github.com/rattlery/binary-heap) ([source](binary-heap)) | Min-heap priority queue with push, pop, peek and sorted drain |
| [`github.com/rattlery/bit-math`](https://rattlery.dev/packages/github.com/rattlery/bit-math) ([source](bit-math)) | Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs |
| [`github.com/rattlery/bitset`](https://rattlery.dev/packages/github.com/rattlery/bitset) ([source](bitset)) | Fixed-length bit set with set algebra and ordered iteration of set bits |
| [`github.com/rattlery/case-convert`](https://rattlery.dev/packages/github.com/rattlery/case-convert) ([source](case-convert)) | Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case |
| [`github.com/rattlery/checked-math`](https://rattlery.dev/packages/github.com/rattlery/checked-math) ([source](checked-math)) | Checked integer helpers that never panic and return `Option` where they can fail |
| [`github.com/rattlery/crc16`](https://rattlery.dev/packages/github.com/rattlery/crc16) ([source](crc16)) | CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants |
| [`github.com/rattlery/crc32`](https://rattlery.dev/packages/github.com/rattlery/crc32) ([source](crc32)) | CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API |
| [`github.com/rattlery/csv`](https://rattlery.dev/packages/github.com/rattlery/csv) ([source](csv)) | RFC 4180 CSV parser and writer with quoted fields |
| [`github.com/rattlery/duration`](https://rattlery.dev/packages/github.com/rattlery/duration) ([source](duration)) | Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported |
| [`github.com/rattlery/fixed-point`](https://rattlery.dev/packages/github.com/rattlery/fixed-point) ([source](fixed-point)) | Q16.16 fixed-point numbers with checked arithmetic that reports overflow |
| [`github.com/rattlery/fixed-vec`](https://rattlery.dev/packages/github.com/rattlery/fixed-vec) ([source](fixed-vec)) | Vector with a fixed capacity that hands the item back instead of growing |
| [`github.com/rattlery/fnv`](https://rattlery.dev/packages/github.com/rattlery/fnv) ([source](fnv)) | FNV-1 and FNV-1a hashes in 32 and 64 bits, one-shot and incremental |
| [`github.com/rattlery/glob`](https://rattlery.dev/packages/github.com/rattlery/glob) ([source](glob)) | Shell-style glob matching with star, question mark, character classes and escapes |
| [`github.com/rattlery/hex`](https://rattlery.dev/packages/github.com/rattlery/hex) ([source](hex)) | Hex encoding in lower or upper case, with strict decoding |
| [`github.com/rattlery/human-size`](https://rattlery.dev/packages/github.com/rattlery/human-size) ([source](human-size)) | Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported |
| [`github.com/rattlery/ini`](https://rattlery.dev/packages/github.com/rattlery/ini) ([source](ini)) | INI parser with sections, comments and lookups. Strict about malformed lines |
| [`github.com/rattlery/ipv4`](https://rattlery.dev/packages/github.com/rattlery/ipv4) ([source](ipv4)) | Strict IPv4 address and CIDR parsing, formatting and containment checks |
| [`github.com/rattlery/json`](https://rattlery.dev/packages/github.com/rattlery/json) ([source](json)) | A strict RFC 8259 JSON parser and compact printer |
| [`github.com/rattlery/levenshtein`](https://rattlery.dev/packages/github.com/rattlery/levenshtein) ([source](levenshtein)) | Levenshtein edit distance for strings, bytes and any slice of comparable items |
| [`github.com/rattlery/luhn`](https://rattlery.dev/packages/github.com/rattlery/luhn) ([source](luhn)) | Luhn check digits: validate a number and compute or append its check digit |
| [`github.com/rattlery/murmur3`](https://rattlery.dev/packages/github.com/rattlery/murmur3) ([source](murmur3)) | MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters |
| [`github.com/rattlery/percent-encoding`](https://rattlery.dev/packages/github.com/rattlery/percent-encoding) ([source](percent-encoding)) | Percent-encode and strictly decode bytes for URL components and form data |
| [`github.com/rattlery/ring-buffer`](https://rattlery.dev/packages/github.com/rattlery/ring-buffer) ([source](ring-buffer)) | A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item |
| [`github.com/rattlery/semver`](https://rattlery.dev/packages/github.com/rattlery/semver) ([source](semver)) | Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching |
| [`github.com/rattlery/sha1`](https://rattlery.dev/packages/github.com/rattlery/sha1) ([source](sha1)) | SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses |
| [`github.com/rattlery/sha256`](https://rattlery.dev/packages/github.com/rattlery/sha256) ([source](sha256)) | SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher |
| [`github.com/rattlery/slug`](https://rattlery.dev/packages/github.com/rattlery/slug) ([source](slug)) | Turn titles into lower-case URL slugs, folding common Latin accents to ASCII |
| [`github.com/rattlery/sorted-map`](https://rattlery.dev/packages/github.com/rattlery/sorted-map) ([source](sorted-map)) | A sorted map on a sorted vector with binary search |
| [`github.com/rattlery/union-find`](https://rattlery.dev/packages/github.com/rattlery/union-find) ([source](union-find)) | Disjoint-set union with path compression and union by size |
| [`github.com/rattlery/url-parts`](https://rattlery.dev/packages/github.com/rattlery/url-parts) ([source](url-parts)) | Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together |
| [`github.com/rattlery/utf8`](https://rattlery.dev/packages/github.com/rattlery/utf8) ([source](utf8)) | UTF-8 validation with error position, char counting, and lossless decode and encode |
| [`github.com/rattlery/uuid`](https://rattlery.dev/packages/github.com/rattlery/uuid) ([source](uuid)) | UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes |
| [`github.com/rattlery/varint`](https://rattlery.dev/packages/github.com/rattlery/varint) ([source](varint)) | LEB128 varints for u64 and zigzag i64, with strict decoding |
