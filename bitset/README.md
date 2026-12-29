# bitset

Fixed-length bit set with set algebra and ordered iteration of set bits.

```
rtly add github.com/rattlery/bitset
```

Without rtly (in deps it is just `bitset`):

```
cargo rattle add rattlery__bitset --index https://files.rattlery.com/rattle-index/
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

It also proves every operation against a plain set of numbers below the length. `set`, `clear` and `toggle` change only that number, and return `false` and change nothing when it is out of range. `union`, `intersection` and `difference` are those of the two sets, cut to the length of the set they are called on. `ones` lists the members in ascending order and `count_ones` counts them.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
