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

It also proves two things for every input. `format` writes weeks, days, hours, minutes, seconds and milliseconds from large to small and leaves out zero parts, and `parse` gives that text back as the same number. `parse` returns `Ok(ms)` exactly when the text fits the grammar in `specs/Duration.antt` and stands for ms milliseconds, at most `u64::MAX`.

Tested, not proved: which error `parse` returns.

Licence: Apache-2.0.
