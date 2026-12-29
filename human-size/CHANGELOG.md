# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `human_size::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that parsing a formatted size gives back the value when no digit was cut off.
- Proves that `parse` accepts only well-formed sizes and returns an error when the value does not fit in a `u64`.
- The README shows the full package name, `github.com/rattlery/human-size`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `kib_to_bytes`, `whole_kib`, each with contracts the build proves.

## 0.1.0

- First release.
