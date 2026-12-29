# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `url_parts::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves that `parse` accepts every URL of the documented shape and that `format` gives back the input.
- The README shows the full package name, `github.com/rattlery/url-parts`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `is_port_digit`, `port_ok`, each with contracts the build proves.

## 0.1.0

- First release.
