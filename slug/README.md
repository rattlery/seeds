# slug

Turn titles into lower-case URL slugs, folding common Latin accents to ASCII.

```
rtly add github.com/rattlery/slug
```

Without rtly (in deps it is just `slug`):

```
cargo rattle add rattlery__slug --index https://files.rattlery.com/rattle-index/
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

It also proves what its four functions return: `slugify` gives the words of `a-z` and `0-9` left after lower-casing and Latin-1 folding, joined by single hyphens, so slugifying a slug changes nothing. `slugify_max` never exceeds the limit and keeps whole words, cutting only a first word that is too long by itself. `is_dash` is true for `-` alone and `is_lower_ascii` for `a-z` alone.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
