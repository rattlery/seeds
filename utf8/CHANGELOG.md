# Changelog

## 0.4.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `utf8::all`.

## 0.4.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.4.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that exactly the well-formed text of RFC 3629 is accepted and that decoding and encoding undo each other.
- The README shows the full package name, `github.com/rattlery/utf8`.

## 0.4.1

- Adds topic keywords.

## 0.4.0

- Proves `len_utf8` is always between 1 and 4.

## 0.3.0

- Adds `cont_payload`, each with contracts the build proves.

## 0.2.0

- Adds `seq_len`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
