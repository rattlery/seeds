# fixed-vec

Vector with a fixed capacity that hands the item back instead of growing.

```
rtly add github.com/rattlery/fixed-vec
```

Without rtly (in deps it is just `fixed_vec`):

```
cargo rattle add rattlery__fixed-vec --index https://files.rattlery.com/rattle-index/
```

```rust
use fixed_vec::FixedVec;

fn main() {
    let mut v: FixedVec<u32> = FixedVec::new(2);
    assert!(v.push(1).is_ok());
    assert!(v.push(2).is_ok());
    assert!(matches!(v.push(3), Err(3)));
    assert!(v.len() == 2);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves every operation against a plain sequence with a capacity: `push` and `insert` add exactly where asked or, when full or out of range, hand the item back and change nothing, and `pop`, `remove`, `get`, `len` and `as_slice` agree with that sequence.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Licence: Apache-2.0.
