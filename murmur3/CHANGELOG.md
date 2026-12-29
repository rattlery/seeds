# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `murmur3::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that the hash is MurmurHash3 x86 32-bit for every input and seed.
- The README shows the full package name, `github.com/rattlery/murmur3`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `tail_len`, `body_len`, each with contracts the build proves.

## 0.1.0

- First release.
