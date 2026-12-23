# human-size

Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported.

```
rtly add github.com/rattlery/human-size
```

```rust
use human_size::{format_binary, parse};

fn main() {
    assert!(format_binary(1536) == "1.5 KiB");
    match parse("1.5 KiB") {
        Ok(n) => assert!(n == 1536),
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `parse` of `format_binary` and of `format_decimal` is exact for whole multiples of each unit, and never above the input otherwise.
- The rounding error of a formatted value is under one tenth of the chosen unit.
- Formatting picks the largest unit that keeps the number at least 1, up to EiB and EB, for every power of 1024 and 1000.
- Parsing accepts spaces and any case in units, fractions up to 18 digits, and reports overflow above `u64::MAX` and bad input.

Licence: Apache-2.0.
