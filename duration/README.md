# duration

Parse and format durations like 1h30m15s as whole milliseconds, with overflow reported.

```
rtly add github.com/rattlery/duration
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

Tested, not proved:

- `parse` of `format` returns the input for a sweep of values, including zero and `u64::MAX`.
- `format` is canonical: units run from large to small, each at most once, and zero parts are left out.
- `parse` accepts weeks, days, hours, minutes, seconds and milliseconds in strictly falling order.
- Empty input, missing numbers or units, unknown units, repeated or out-of-order units and overflow are rejected.

Licence: Apache-2.0.
