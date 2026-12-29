# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `binary_heap::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function but `left_child` returns and never panics, for every input its contract allows, unless memory or stack runs out, given an item `cmp` that does the same.
- Proves that `push` adds exactly one item, that `pop` takes out exactly the one it returns, and that `into_sorted_vec` returns every item once.
- The README shows the full package name, `github.com/rattlery/binary-heap`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `parent_index`, `left_child`, each with contracts the build proves.

## 0.1.0

- First release.
