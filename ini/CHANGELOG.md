# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `ini::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves which value `get` returns, how names and values are trimmed, which lines `parse` refuses, and which sections and keys are listed.
- Looks up a section or key about 40% faster in a large file.
- The README shows the full package name, `github.com/rattlery/ini`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `is_comment_byte`, `is_blank_byte`, each with contracts the build proves.

## 0.1.0

- First release.
