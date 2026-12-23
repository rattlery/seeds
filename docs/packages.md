# Packages

Every package here is published to [Rattlery](https://rattlery.dev) as `rattlery/<name>`. Add one with `rtly add github.com/rattlery/<name>`.

| Package | What it does |
| --- | --- |
| [`github.com/rattlery/adler32`](adler32) | Adler-32 checksum, one-shot and incremental |
| [`github.com/rattlery/ascii`](ascii) | ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings |
| [`github.com/rattlery/base32`](base32) | RFC 4648 base32, padded and unpadded, with strict decoding |
| [`github.com/rattlery/base64`](base64) | RFC 4648 base64 and base64url, padded and unpadded, with strict decoding |
| [`github.com/rattlery/binary-heap`](binary-heap) | Min-heap priority queue with push, pop, peek and sorted drain |
| [`github.com/rattlery/bit-math`](bit-math) | Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs |
| [`github.com/rattlery/bitset`](bitset) | Fixed-length bit set with set algebra and ordered iteration of set bits |
| [`github.com/rattlery/case-convert`](case-convert) | Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case |
| [`github.com/rattlery/checked-math`](checked-math) | Checked integer helpers that never panic and return `Option` where they can fail |
| [`github.com/rattlery/crc16`](crc16) | CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants |
| [`github.com/rattlery/crc32`](crc32) | CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API |
| [`github.com/rattlery/csv`](csv) | RFC 4180 CSV parser and writer with quoted fields |
| [`github.com/rattlery/duration`](duration) | Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported |
| [`github.com/rattlery/fixed-point`](fixed-point) | Q16.16 fixed-point numbers with checked arithmetic that reports overflow |
| [`github.com/rattlery/fixed-vec`](fixed-vec) | Vector with a fixed capacity that hands the item back instead of growing |
| [`github.com/rattlery/fnv`](fnv) | FNV-1 and FNV-1a hashes in 32 and 64 bits, one-shot and incremental |
| [`github.com/rattlery/glob`](glob) | Shell-style glob matching with star, question mark, character classes and escapes |
| [`github.com/rattlery/hex`](hex) | Hex encoding in lower or upper case, with strict decoding |
| [`github.com/rattlery/human-size`](human-size) | Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported |
| [`github.com/rattlery/ini`](ini) | INI parser with sections, comments and lookups. Strict about malformed lines |
| [`github.com/rattlery/ipv4`](ipv4) | Strict IPv4 address and CIDR parsing, formatting and containment checks |
| [`github.com/rattlery/json`](json) | A strict RFC 8259 JSON parser and compact printer |
| [`github.com/rattlery/levenshtein`](levenshtein) | Levenshtein edit distance for strings, bytes and any slice of comparable items |
| [`github.com/rattlery/luhn`](luhn) | Luhn check digits: validate a number and compute or append its check digit |
| [`github.com/rattlery/murmur3`](murmur3) | MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters |
| [`github.com/rattlery/percent-encoding`](percent-encoding) | Percent-encode and strictly decode bytes for URL components and form data |
| [`github.com/rattlery/ring-buffer`](ring-buffer) | A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item |
| [`github.com/rattlery/semver`](semver) | Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching |
| [`github.com/rattlery/sha1`](sha1) | SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses |
| [`github.com/rattlery/sha256`](sha256) | SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher |
| [`github.com/rattlery/slug`](slug) | Turn titles into lower-case URL slugs, folding common Latin accents to ASCII |
| [`github.com/rattlery/sorted-map`](sorted-map) | A sorted map on a sorted vector with binary search |
| [`github.com/rattlery/union-find`](union-find) | Disjoint-set union with path compression and union by size |
| [`github.com/rattlery/url-parts`](url-parts) | Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together |
| [`github.com/rattlery/utf8`](utf8) | UTF-8 validation with error position, char counting, and lossless decode and encode |
| [`github.com/rattlery/uuid`](uuid) | UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes |
| [`github.com/rattlery/varint`](varint) | LEB128 varints for u64 and zigzag i64, with strict decoding |
