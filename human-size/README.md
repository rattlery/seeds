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

It also proves two things for every input. Formatting gives the plain byte count below one unit, and otherwise the largest unit the value reaches with one decimal, cut off rather than rounded. `parse` returns `Ok(n)` exactly when the text fits the grammar in `specs/HumanSize.antt` and stands for n bytes, n at most `u64::MAX`.

Tested, not proved: which error `parse` returns, and that `parse` gives back a formatted value exactly for whole multiples of each unit and never above it otherwise.

Licence: Apache-2.0.
