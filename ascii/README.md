# ascii

ASCII case conversion, classification, trimming and case-insensitive comparison over bytes and strings.

Install:

`rtly add github.com/rattlery/ascii`

```rust
use ascii::{eq_ignore_case_str, to_lower_str, trim_str};

fn main() {
    let s = trim_str("  Hello \n");
    assert!(to_lower_str(s).as_str() == "hello");
    assert!(eq_ignore_case_str(s, "HELLO"));
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Case conversion changes only A to Z and a to z.
- Class counts over all 256 bytes match the ASCII table.
- Trimming removes only space, tab, line feed, form feed and carriage return.
- eq_ignore_case ignores only ASCII case.
- Non-ASCII characters pass through unchanged.

## Licence

Apache-2.0.
