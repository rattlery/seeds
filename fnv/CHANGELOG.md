# Changelog

## 0.1.5

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that all four hashes match the published FNV definition, and that FNV-1a gives the same hash fed in one go or in pieces.
- The README shows the full package name, `github.com/rattlery/fnv`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `low_lane`, `step_ok`, each with contracts the build proves.

## 0.1.0

- First release.
