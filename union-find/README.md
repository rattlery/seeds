# union-find

Disjoint-set union with path compression and union by size.

```
rtly add github.com/rattlery/union-find
```

```rust
use union_find::UnionFind;

fn main() {
    let mut uf = UnionFind::new(5);
    uf.union(0, 1);
    uf.union(3, 4);
    assert!(uf.connected(0, 1) == Some(true));
    assert!(uf.connected(1, 3) == Some(false));
    assert!(uf.count() == 3);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `connected`, `count` and `size_of` match a plain component-labelling model on a long mixed sequence of unions.
- `union` returns `true` exactly when it merges two different sets.
- Out-of-range elements return `None` or `false` and change nothing.
- A size of zero is allowed, and long chains stay fast and correct.

Licence: Apache-2.0.
