# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `base32::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that the encoders write exactly the RFC 4648 text and that decoding it gives back the bytes.
- Proves that the decoders accept only what the matching encoder writes.
- The README shows the full package name, `github.com/rattlery/base32`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `groups_of_five`, `index_ok`, each with contracts the build proves.

## 0.1.0

- First release.
