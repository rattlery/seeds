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

It also proves every operation against a plain set of numbers below the length: `set`, `clear` and `toggle` change only that number, `union`, `intersection` and `difference` are those of the two sets, and `ones` and `count_ones` list and count the members in ascending order.

Licence: Apache-2.0.
