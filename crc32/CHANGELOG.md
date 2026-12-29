# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `crc32::all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that CRC-32 and CRC-32C match bit by bit division, fed in one go or in pieces.
- The README shows the full package name, `github.com/rattlery/crc32`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `table_slot`, each with contracts the build proves.

## 0.2.0

- Adds `shift_byte`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
