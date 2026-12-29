# Changelog

## 0.1.5

- A plain Rattle app can now use this package without `#[unconfined]`. The code and contracts are unchanged. Names used in proofs now include `all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every function returns and never panics, for every input unless memory or stack runs out.
- Proves what `words` and every conversion return, with separators only between words.
- Corrects the README: only snake and kebab case are proved to stay the same when converted twice.
- The README shows the full package name, `github.com/rattlery/case-convert`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `is_word_sep`, `is_underscore`, each with contracts the build proves.

## 0.1.0

- First release.
