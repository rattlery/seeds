# ascii

ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings.

```
rtly add github.com/rattlery/ascii
```

Without rtly (in deps it is just `ascii`):

```
cargo rattle add rattlery__ascii --index https://files.rattlery.com/rattle-index/
```

```rust
use ascii::{eq_ignore_case_str, to_lower_str, trim_str};

fn main() {
    let s = trim_str("  Hello \n");
    assert!(to_lower_str(s).as_str() == "hello");
    assert!(eq_ignore_case_str(s, "HELLO"));
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what every public function returns: each class is true exactly for its ASCII bytes, case conversion changes only the letters and doing it twice is the same as once, trimming cuts every space, tab, newline, form feed and carriage return from the ends and nothing else, and comparison ignores only ASCII case.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Licence: Apache-2.0.
