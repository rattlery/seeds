# Changelog

## 0.1.5

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that decoding gives back the number and its byte count.
- Proves that encoding is shortest and that decoding refuses cut-off, padded and too-large input.
- The README shows the full package name, `github.com/rattlery/varint`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `groups_for_bits`, `payload_bits`, each with contracts the build proves.

## 0.1.0

- First release.
