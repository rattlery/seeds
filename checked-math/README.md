# checked-math

Checked integer helpers that never panic and return `Option` where they can fail.

Install: `rtly add github.com/rattlery/checked-math`

```rust
use checked_math::{align_up_u64, mul_div_u64};

fn main() {
    let scaled = mul_div_u64(u64::MAX, 3, 4);
    let aligned = align_up_u64(13, 8);
    assert!(scaled.is_some());
    assert!(aligned == Some(16));
}
```

Each function comes in `u64`, `u32` and `usize` forms, named with a suffix such as `_u32`. They are `checked_pow`, `isqrt`, `gcd`, `lcm`, `mul_div`, `ceil_div`, `align_up` and `align_down`.

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- `checked_pow` returns `None` exactly when the result overflows.
- `isqrt` is the floor of the square root.
- `gcd` divides both inputs and `lcm` reports overflow.
- `mul_div` has no intermediate overflow.
- `ceil_div` is the least quotient that covers the input.
- `align_up` and `align_down` give a multiple of a power of two and reject other alignments.

Licence: Apache-2.0.
