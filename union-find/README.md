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

It also proves that `find` returns a representative of the class, `union` joins exactly the two classes and leaves the others, and `connected`, `count` and `size_of` answer for those classes. An index out of range gives `None` or `false` and changes nothing, and apart from `new`, which allocates, every function returns without panicking.

Licence: Apache-2.0.
