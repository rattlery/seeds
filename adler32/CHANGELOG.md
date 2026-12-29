# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `adler32::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that every checksum is the Adler-32 of RFC 1950, fed in one go or in pieces.
- The README shows the full package name, `github.com/rattlery/adler32`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `reduce_sum`, `low_half`, each with contracts the build proves.

## 0.1.0

- First release.
