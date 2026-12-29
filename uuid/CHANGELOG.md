# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `uuid::all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that `parse` accepts exactly the 8-4-4-4-12 form and reads back what `to_string` prints.
- Proves that version, variant, v4 and v7 follow the bit layout of RFC 9562.
- The README shows the full package name, `github.com/rattlery/uuid`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `with_version`, each with contracts the build proves.

## 0.2.0

- Adds `variant_bits`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
