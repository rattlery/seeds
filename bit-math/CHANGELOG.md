# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `bit_math::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that field reads and writes, sign extension, powers of two and logs are exact, with `None` exactly when there is no answer.
- The README shows the full package name, `github.com/rattlery/bit-math`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `half_up`, `half_down`, each with contracts the build proves.

## 0.1.0

- First release.
