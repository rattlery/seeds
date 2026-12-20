# glob

Shell-style glob matching with star, question mark, character classes and escapes.

```
rtly add rattlery/glob
```

```rust
use glob::matches;

fn main() {
    assert!(matches("*.rs", "main.rs"));
    assert!(matches("file-[0-9]?.txt", "file-7a.txt"));
    assert!(!matches("a*b", "acd"));
}
```

## What is checked

Proved by the Rattle build:

- Memory safe.
- No undefined behaviour.
- Both hold in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Matching agrees with a plain recursive reference for every pattern up to length 4 over `a`, `b`, `*` and `?` against every text up to length 5.
- A pattern with no wildcards matches only itself, and `*` matches everything.
- Classes support ranges, negation with `!` or `^` and escaped characters, and an unclosed `[` is a literal.
- Matching is by character, so `?` matches one whole non-ASCII character, and long inputs run in linear-ish time without blowing up.

Licence: Apache-2.0.
