# Changelog

## 0.4.4

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.4.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.4.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves what every function returns: which bytes each class holds, and that case conversion, trimming and comparison touch only ASCII.
- The README shows the full package name, `github.com/rattlery/ascii`.

## 0.4.1

- Adds topic keywords.

## 0.4.0

- Proves `to_lower_byte` and `to_upper_byte` map exactly the letters and leave other bytes alone.

## 0.3.0

- Adds `is_printable`, each with contracts the build proves.

## 0.2.0

- Adds `digit_value`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
