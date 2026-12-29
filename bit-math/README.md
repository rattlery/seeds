# bit-math

Checked bit tricks: field extract and insert, sign extension, powers of two and integer logs.

```
rtly add github.com/rattlery/bit-math
```

Without rtly (in deps it is just `bit_math`):

```
cargo rattle add rattlery__bit-math --index https://files.rattlery.com/rattle-index/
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

It also proves what every public function returns, for every input its contract allows (`half_up` takes at most 2^63 - 1). `extract`, `insert` and `sign_extend` match their arithmetic meaning by division and remainder by powers of two, and give `None` exactly when the width is zero, the field leaves the 64 bits or the value does not fit the width. `extract` reads back what `insert` wrote while the other bits stay. `ilog2` rounds down, `ceil_log2` rounds up and `next_pow2` is the smallest power of two not below the input. The logs give `None` exactly for zero, `next_pow2` exactly when the power does not fit in `u64`. `is_pow2` is true exactly for the powers of two.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Licence: Apache-2.0.
