# duration

Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported.

```
rtly add github.com/rattlery/duration
```

Without rtly (in deps it is just `duration`):

```
cargo rattle add rattlery__duration --index https://files.rattlery.com/rattle-index/
```

```rust
use duration::{format, parse};

fn main() {
    match parse("1h30m15s") {
        Ok(ms) => {
            assert!(ms == 5_415_000);
            assert!(format(ms) == "1h30m15s");
        }
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `format` writes weeks, days, hours, minutes, seconds and milliseconds with zero parts left out, `0s` for zero, and that `parse` of that text returns the input for every `u64`.
`parse` returns `Ok` only for numbers with units in strictly falling order, with exactly their sum, and an error for every other input, overflow included.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved: which error `parse` returns.

Licence: Apache-2.0.
