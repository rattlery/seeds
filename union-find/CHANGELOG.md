# Changelog

## 0.1.5

- A plain Rattle app can call every function without `#[unconfined]`. The code, contracts and public names are unchanged. Claims now name each function under `union_find::all`.

## 0.1.4

- Every public function, type and constant has a doc comment. The code, contracts and proofs are unchanged.

## 0.1.3

- Proves that every method of `UnionFind` except `new` returns and never panics.
- Proves that `union` joins exactly the two classes and leaves the others.
- The README shows the full package name, `github.com/rattlery/union-find`.

## 0.1.2

- Adds topic keywords.

## 0.1.1

- Adds `in_range`, `smaller`, each with contracts the build proves.

## 0.1.0

- First release.
