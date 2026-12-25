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

It also proves that `format_binary` and `format_decimal` write the largest unit that keeps the number at least 1, with one decimal cut off and left out when zero, and that `parse` of that text returns the value whenever no digit was cut off.
`parse` returns `Ok` only for spaces, digits, an optional point with more digits (of which 18 count), an optional unit in any case and spaces, with exactly the value they give, and an error for every other input, overflow included.

Tested, not proved:

- Which error `parse` returns.
- `parse` of formatted text whose digits were cut off is never above the input, and less than one tenth of the unit plus one byte below it.

Licence: Apache-2.0.
