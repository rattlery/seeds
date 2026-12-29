# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `sorted_map::all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out, given a key `cmp` that does the same.
- Proves that `insert`, `remove`, `get` and `iter` lose, add or mix up no entry, whatever the key comparison answers.
- Fixes `upper_mid` overflowing on the widest range.
- The README shows the full package name, `github.com/rattlery/sorted-map`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `upper_mid`, each with contracts the build proves.

## 0.2.0

- Adds `clamp_index`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
