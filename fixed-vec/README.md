# fixed-vec

Vector with a fixed capacity that hands the item back instead of growing.

```
rtly add github.com/rattlery/fixed-vec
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

Tested, not proved:

- The length never exceeds the capacity, and a full push or insert returns the item.
- `push`, `pop`, `insert` and `remove` match a plain `Vec` model on a mixed sequence of operations.
- `get` and `as_slice` agree with the model, and bad indexes return `None` or hand the item back.
- Capacity zero is allowed and rejects every push.

Licence: Apache-2.0.
