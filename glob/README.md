# glob

Shell-style glob matching with star, question mark, character classes and escapes.

```
rtly add github.com/rattlery/glob
```

Without rtly (in deps it is just `glob`):

```
cargo rattle add rattlery__glob --index https://files.rattlery.com/rattle-index/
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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `matches` returns true exactly when a recursive definition of the pattern language says so, for every pattern and text: `*`, `?`, classes with ranges, negation and escapes, and an unclosed `[` as a literal, all matched by character. That definition is `specs/Glob.antt`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Matching agrees with a plain recursive reference for every pattern up to length 4 over `a`, `b`, `*` and `?` against every text up to length 5.
- A pattern with no wildcards matches only itself, and `*` matches everything.
- Two patterns with several stars give the right answer on a text of 3,000 characters.

Licence: Apache-2.0.
