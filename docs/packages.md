# Packages

Every package here is published to [Rattlery](https://rattlery.dev) as `github.com/rattlery/<name>`. Add one with `rtly add github.com/rattlery/<name>`. To build them from a clone, see [Build from source](../README.md#build-from-source).

The Rattle build proves every package memory safe, and the last column names what else is proved. A contract says what a function returns when it returns. Each package README says it in full.

| Package | What it does | Proved |
| --- | --- | --- |
| [`github.com/rattlery/adler32`](https://rattlery.dev/packages/github.com/rattlery/adler32) ([source](adler32)) | Adler-32 checksum, one-shot and incremental | RFC 1950 checksum |
| [`github.com/rattlery/ascii`](https://rattlery.dev/packages/github.com/rattlery/ascii) ([source](ascii)) | ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings | What every function returns |
| [`github.com/rattlery/base32`](https://rattlery.dev/packages/github.com/rattlery/base32) ([source](base32)) | RFC 4648 base32, padded and unpadded, with strict decoding | Round trip, strict RFC 4648, never panics |
| [`github.com/rattlery/base64`](https://rattlery.dev/packages/github.com/rattlery/base64) ([source](base64)) | RFC 4648 base64 and base64url, padded and unpadded, with strict decoding | Round trip, strict RFC 4648, never panics |
| [`github.com/rattlery/binary-heap`](https://rattlery.dev/packages/github.com/rattlery/binary-heap) ([source](binary-heap)) | Min-heap priority queue with push, pop, peek and sorted drain | No item lost or added |
| [`github.com/rattlery/bit-math`](https://rattlery.dev/packages/github.com/rattlery/bit-math) ([source](bit-math)) | Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs | Exact results |
| [`github.com/rattlery/bitset`](https://rattlery.dev/packages/github.com/rattlery/bitset) ([source](bitset)) | Fixed-length bit set with set algebra and ordered iteration of set bits | Behaves as a set |
| [`github.com/rattlery/case-convert`](https://rattlery.dev/packages/github.com/rattlery/case-convert) ([source](case-convert)) | Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case | What every conversion returns |
| [`github.com/rattlery/checked-math`](https://rattlery.dev/packages/github.com/rattlery/checked-math) ([source](checked-math)) | Checked integer helpers that never panic and return `Option` where they can fail | Exact results and rounding |
| [`github.com/rattlery/crc16`](https://rattlery.dev/packages/github.com/rattlery/crc16) ([source](crc16)) | CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants | Matches the CRC definition |
| [`github.com/rattlery/crc32`](https://rattlery.dev/packages/github.com/rattlery/crc32) ([source](crc32)) | CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API | Matches the CRC definition |
| [`github.com/rattlery/csv`](https://rattlery.dev/packages/github.com/rattlery/csv) ([source](csv)) | RFC 4180 CSV parser and writer with quoted fields | Round trip, RFC 4180 reading, never panics |
| [`github.com/rattlery/duration`](https://rattlery.dev/packages/github.com/rattlery/duration) ([source](duration)) | Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported | Round trip, exact sums, no silent overflow, never panics |
| [`github.com/rattlery/fixed-point`](https://rattlery.dev/packages/github.com/rattlery/fixed-point) ([source](fixed-point)) | Q16.16 fixed-point numbers with checked arithmetic that reports overflow | Exact results and rounding |
| [`github.com/rattlery/fixed-vec`](https://rattlery.dev/packages/github.com/rattlery/fixed-vec) ([source](fixed-vec)) | Vector with a fixed capacity that hands the item back instead of growing | Behaves as a bounded list |
| [`github.com/rattlery/fnv`](https://rattlery.dev/packages/github.com/rattlery/fnv) ([source](fnv)) | FNV-1 and FNV-1a hashes in 32 and 64 bits, with incremental hashing for FNV-1a | Matches the FNV definition |
| [`github.com/rattlery/glob`](https://rattlery.dev/packages/github.com/rattlery/glob) ([source](glob)) | Shell-style glob matching with star, question mark, character classes and escapes | Matching follows the pattern rules, never panics |
| [`github.com/rattlery/hex`](https://rattlery.dev/packages/github.com/rattlery/hex) ([source](hex)) | Hex encoding in lower or upper case, with strict decoding | Round trip, strict decoding, never panics |
| [`github.com/rattlery/human-size`](https://rattlery.dev/packages/github.com/rattlery/human-size) ([source](human-size)) | Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported | Round trip of exact sizes, never panics |
| [`github.com/rattlery/ini`](https://rattlery.dev/packages/github.com/rattlery/ini) ([source](ini)) | INI parser with sections, comments and lookups. Strict about malformed lines | Lookups and rejected lines, never panics |
| [`github.com/rattlery/ipv4`](https://rattlery.dev/packages/github.com/rattlery/ipv4) ([source](ipv4)) | Strict IPv4 address and CIDR parsing, formatting and containment checks | Strict address parsing, containment, never panics |
| [`github.com/rattlery/json`](https://rattlery.dev/packages/github.com/rattlery/json) ([source](json)) | A strict RFC 8259 JSON parser and compact printer | Accepts only RFC 8259, string round trip, never panics |
| [`github.com/rattlery/levenshtein`](https://rattlery.dev/packages/github.com/rattlery/levenshtein) ([source](levenshtein)) | Levenshtein edit distance for strings, bytes and any slice of comparable items | Edit distance for text and bytes |
| [`github.com/rattlery/luhn`](https://rattlery.dev/packages/github.com/rattlery/luhn) ([source](luhn)) | Luhn check digits: validate a number and compute or append its check digit | Luhn validity |
| [`github.com/rattlery/murmur3`](https://rattlery.dev/packages/github.com/rattlery/murmur3) ([source](murmur3)) | MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters | Matches MurmurHash3 |
| [`github.com/rattlery/percent-encoding`](https://rattlery.dev/packages/github.com/rattlery/percent-encoding) ([source](percent-encoding)) | Percent-encode and strictly decode bytes for URL components and form data | Round trip, allowed characters, never panics |
| [`github.com/rattlery/ring-buffer`](https://rattlery.dev/packages/github.com/rattlery/ring-buffer) ([source](ring-buffer)) | A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item | Behaves as a bounded queue |
| [`github.com/rattlery/semver`](https://rattlery.dev/packages/github.com/rattlery/semver) ([source](semver)) | Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching | SemVer precedence, never panics |
| [`github.com/rattlery/sha1`](https://rattlery.dev/packages/github.com/rattlery/sha1) ([source](sha1)) | SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses | FIPS 180-4 digest |
| [`github.com/rattlery/sha256`](https://rattlery.dev/packages/github.com/rattlery/sha256) ([source](sha256)) | SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher | FIPS 180-4 digest |
| [`github.com/rattlery/slug`](https://rattlery.dev/packages/github.com/rattlery/slug) ([source](slug)) | Turn titles into lower-case URL slugs, folding common Latin accents to ASCII | Slug shape and length limit |
| [`github.com/rattlery/sorted-map`](https://rattlery.dev/packages/github.com/rattlery/sorted-map) ([source](sorted-map)) | A sorted map on a sorted vector with binary search | No entry lost or added |
| [`github.com/rattlery/union-find`](https://rattlery.dev/packages/github.com/rattlery/union-find) ([source](union-find)) | Disjoint-set union with path compression and union by size | Union joins the right classes |
| [`github.com/rattlery/url-parts`](https://rattlery.dev/packages/github.com/rattlery/url-parts) ([source](url-parts)) | Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together | Accepted shape, rebuilds input, never panics |
| [`github.com/rattlery/utf8`](https://rattlery.dev/packages/github.com/rattlery/utf8) ([source](utf8)) | UTF-8 validation with error position, char counting, and lossless decode and encode | Exactly RFC 3629, never panics |
| [`github.com/rattlery/uuid`](https://rattlery.dev/packages/github.com/rattlery/uuid) ([source](uuid)) | UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes | Text form and bit layout, never panics |
| [`github.com/rattlery/varint`](https://rattlery.dev/packages/github.com/rattlery/varint) ([source](varint)) | LEB128 varints for u64 and zigzag i64, with strict decoding | Round trip, strict decoding, never panics |
