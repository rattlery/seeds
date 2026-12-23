# slug

Turn titles into lower-case URL slugs, folding common Latin accents to ASCII.

```
rtly add github.com/rattlery/slug
```

```rust
use slug::{slugify, slugify_max};

fn main() {
    assert!(slugify("Caf\u{e9} au Lait: 100% Good!") == "cafe-au-lait-100-good");
    assert!(slugify_max("one two three", 7) == "one-two");
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Output holds only `a-z`, `0-9` and single `-`, never leading or trailing.
- `slugify` is idempotent.
- Latin-1 letters fold to ASCII, with `\u{df}` becoming `ss` and the ligature `\u{e6}` becoming `ae`, and other symbols act as separators.
- `slugify_max` never exceeds the limit and cuts on a word boundary where it can.

Licence: Apache-2.0.
