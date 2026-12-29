# sorted-map

A sorted map on a sorted vector with binary search.

```
rtly add github.com/rattlery/sorted-map
```

Without rtly (in deps it is just `sorted_map`):

```
cargo rattle add rattlery__sorted-map --index https://files.rattlery.com/rattle-index/
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves, for every key type and whatever its comparison answers:

- `len`, `is_empty` and `iter` agree with the entries of the map, and `iter` yields each one once, in the order they are stored.
- `insert` adds exactly the given key and value and returns `None`, or replaces the value of one entry and returns the old value. Every other entry stays.
- `remove` takes out exactly one entry and returns its value, or returns `None` and changes nothing.
- `get` returns `None` or a value that the map holds. A change through `get_mut` reaches one entry only, and `None` from it changes nothing.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out. This assumes that the key's `cmp` returns and never panics.

Nothing above says which key was found. In the Rust dialect `Ord` carries no laws a proof can use, so what depends on the order is tested, not proved:

- Iteration is in strictly ascending key order.
- `get`, `get_mut`, `contains_key` and `remove` find exactly the inserted keys, and `insert` replaces only an equal key.

Licence: Apache-2.0.
