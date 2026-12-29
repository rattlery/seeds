# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `sha256::all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that hashing in one go or in pieces gives the FIPS 180-4 digest, for inputs under 2^61 bytes.
- The README shows the full package name, `github.com/rattlery/sha256`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `rounds_left`, each with contracts the build proves.

## 0.2.0

- Adds `padding_len`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
