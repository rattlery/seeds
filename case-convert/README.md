# case-convert

Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case.

```
rtly add github.com/rattlery/case-convert
```

Without rtly (in deps it is just `case_convert`):

```
cargo rattle add rattlery__case-convert --index https://files.rattlery.com/rattle-index/
```

```rust
use case_convert::{to_camel, to_snake};

fn main() {
    assert!(to_snake("parseHTTPResponse") == "parse_http_response");
    assert!(to_camel("hello_world-again") == "helloWorldAgain");
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what `words` and every conversion return for every input, as written out in `specs/Cases.antt`. A new word starts after any other character, at a capital that follows a small letter or digit, and at the last capital of a run when a small letter follows it. Each result is words of letters, digits and non-ASCII bytes, in the case the format asks for in ASCII, with the separator only between two words. Converting to snake or kebab case twice is the same as once.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Converting snake to camel or Pascal case and back returns the snake form when every word is two or more lowercase ASCII letters.

Licence: Apache-2.0.
