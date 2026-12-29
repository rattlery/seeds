# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `duration::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that parsing a formatted duration gives back the same milliseconds.
- Proves that `parse` accepts only units in falling order, with exactly their sum, and refuses a total that does not fit in `u64`.
- The README shows the full package name, `github.com/rattlery/duration`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `secs_to_ms`, `minute_part`, each with contracts the build proves.

## 0.1.0

- First release.
