# Changelog

## 0.1.5

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out, given an item `eq` that does the same.
- Proves that the distance for text or bytes follows the definition of edit distance and is symmetric.
- The README shows the full package name, `github.com/rattlery/levenshtein`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `min_of_three`, `cost_of`, each with contracts the build proves.

## 0.1.0

- First release.
