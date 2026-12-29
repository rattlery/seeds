# Changelog

## 0.3.4

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `base64::all`.

## 0.3.3

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.3.2

- Proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.
- Proves that the encoders write exactly the RFC 4648 text and that decoding it gives back the bytes.
- Proves that each decoder accepts only what its matching encoder writes.
- The README shows the full package name, `github.com/rattlery/base64`.

## 0.3.1

- Adds topic keywords.

## 0.3.0

- Adds `padding_for`, each with contracts the build proves.

## 0.2.0

- Adds `decoded_max`, each with contracts the build proves.

## 0.1.1

- Adds proved contracts, listed one by one on the package page.

## 0.1.0

- First release.
