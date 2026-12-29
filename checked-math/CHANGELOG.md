# Changelog

## 0.3.4

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves what every function returns, rounding included, and that `None` comes exactly when no result fits or exists.
- The README shows the full package name, `github.com/rattlery/checked-math`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `clamp_u64`, each with contracts the build proves.

## 0.2.0

- Adds `abs_diff_u64`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
