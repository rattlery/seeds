# bitset

Fixed-length bit set with set algebra and ordered iteration of set bits.

```
rtly add github.com/rattlery/bitset
```

```rust
use bitset::BitSet;

fn main() {
    let mut a = BitSet::new(100);
    a.set(3);
    a.set(70);
    let mut b = BitSet::new(100);
    b.set(70);
    assert!(a.intersection(&b).count_ones() == 1);
    assert!(a.ones() == vec![3, 70]);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `set`, `clear`, `toggle` and `get` match a plain `Vec<bool>` model, including across 64-bit word edges.
- `count_ones` and `ones` match the model, and `ones` is strictly ascending.
- `union`, `intersection` and `difference` match the model.
- Out-of-range indexes are reported and change nothing, and a length of zero is allowed.

Licence: Apache-2.0.
