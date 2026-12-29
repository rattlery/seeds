# checked-math

Checked integer helpers that never panic and return `Option` where they can fail.

```
rtly add github.com/rattlery/checked-math
```

Without rtly (in deps it is just `checked_math`):

```
cargo rattle add rattlery__checked-math --index https://files.rattlery.com/rattle-index/
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what every function returns, for all inputs and all three widths. `gcd` is the greatest common divisor, `lcm` the least common multiple, `isqrt` the square root rounded down and `checked_pow` the power. `mul_div` is `a * b / c` rounded down, `ceil_div` is the quotient rounded up, and `align_up` and `align_down` give the nearest multiple of the alignment above or below. Those that return `Option` give `None` exactly when the result does not fit, the divisor is zero or the alignment is not a power of two. The `u64` helpers for saturating add and subtract, minimum, maximum, difference and clamp return their exact value, `clamp_u64` for `lo` at most `hi`.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Licence: Apache-2.0.
