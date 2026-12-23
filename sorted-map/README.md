# sorted-map

A sorted map on a sorted vector with binary search.

    rtly add github.com/rattlery/sorted-map

```rust
use sorted_map::SortedMap;

fn main() {
    let mut m: SortedMap<u32, u32> = SortedMap::new();
    m.insert(2, 20);
    m.insert(1, 10);
    assert!(m.get(&1) == Some(&10));
    for (k, v) in m.iter() {
        assert!(*v == *k * 10);
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Iteration is in strictly ascending key order.
- Get finds exactly the inserted keys.
- Insert replaces and returns the old value.
- Remove returns the stored value and keeps order.
- Length matches the number of distinct keys.

Licence: Apache-2.0.
