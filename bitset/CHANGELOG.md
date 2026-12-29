# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `bitset::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that every operation behaves like a plain set of numbers below the length.
- The README shows the full package name, `github.com/rattlery/bitset`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `word_index`, `bit_offset`, each with contracts the build proves.

## 0.1.0

- First release.
