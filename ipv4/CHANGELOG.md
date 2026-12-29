# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `ipv4::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that `parse` accepts exactly the text `format` writes, and that `cidr_contains` compares the leading bits.
- The contract of `join_octets` now states the exact number it returns. Before, it held for any `u32`.
- The README shows the full package name, `github.com/rattlery/ipv4`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `octet_ok`, `join_octets`, each with contracts the build proves.

## 0.1.0

- First release.
