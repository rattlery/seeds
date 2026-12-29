# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `json::all`, and the JSON value type as `types.all-Value`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that `parse` accepts only JSON text as RFC 8259 writes it, nested at most 128 deep, and returns the value the text spells.
- Proves that `parse` never rejects `null`, `true`, `false` or a number that `f64` reads as finite.
- Proves that a printed string parses back unchanged.
- The README shows the full package name, `github.com/rattlery/json`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `depth_ok`, each with contracts the build proves.

## 0.2.0

- Adds `is_digit_byte`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
