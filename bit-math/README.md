# bit-math

Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs.

```
rtly add github.com/rattlery/bit-math
```

```rust
use bit_math::{extract, next_pow2, sign_extend};

fn main() {
    assert!(extract(0b1011_0000, 4, 4) == Some(0b1011));
    assert!(sign_extend(0xFF, 8) == Some(-1));
    assert!(next_pow2(17) == Some(32));
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `extract` returns exactly what `insert` stored and leaves every other bit alone, for all valid positions and widths of a sample.
- `sign_extend` agrees with the value for every in-range signed integer of each width, and rejects values that do not fit.
- `next_pow2` is the least power of two at or above the input and `None` on overflow, and `ilog2` and `ceil_log2` match a loop reference.
- Out-of-range positions and widths return `None` instead of panicking.

Licence: Apache-2.0.
