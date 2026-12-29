# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `fixed_vec::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that every operation behaves like a plain sequence with a capacity, and that a refused item is handed back.
- The README shows the full package name, `github.com/rattlery/fixed-vec`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `has_room`, `room_left`, each with contracts the build proves.

## 0.1.0

- First release.
