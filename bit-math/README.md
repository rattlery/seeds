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

It also proves what every public function returns, for all inputs: `extract`, `insert` and `sign_extend` match their arithmetic meaning by division and remainder by powers of two, and `extract` reads back what `insert` wrote while the other bits stay. `ilog2`, `ceil_log2`, `next_pow2` and `is_pow2` are exact, and give `None` exactly when there is no answer.

Licence: Apache-2.0.
