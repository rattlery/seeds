# human-size

Format byte counts as 1.5 KiB or 1.5 kB and parse them back, with overflow reported.

```
rtly add github.com/rattlery/human-size
```

Without rtly (in deps it is just `human_size`):

```
cargo rattle add rattlery__human-size --index https://files.rattlery.com/rattle-index/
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

It also proves that `format_binary` and `format_decimal` write the largest unit up to EiB or EB that keeps the number at least 1 (0 is `0 B`), with the first decimal, not rounded, and no decimal when it is zero. `parse` of that text returns the value whenever no digit was dropped.
`parse` returns `Ok` exactly for spaces, digits, an optional point with more digits (only the first 18 count), spaces, an optional unit in any case and spaces. The result is the value they give, rounded down to a whole byte. `K` and `KiB` mean 1024, `KB` means 1000, and so on up to `E`. Every other input is an error, and so is a value above `u64::MAX`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Which error `parse` returns.
- `parse` of formatted text is never above the input, and at most a tenth of the input plus one byte below it, on sample sizes below 4 TB.

Licence: Apache-2.0.
