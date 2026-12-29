# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `luhn::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Fixes an overflow in the digit sum at about 477 million digits.
- Proves that `is_valid` follows the Luhn sum and that every number `append` returns is valid.
- The README shows the full package name, `github.com/rattlery/luhn`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `double_digit`, each with contracts the build proves.

## 0.1.0

- First release.
