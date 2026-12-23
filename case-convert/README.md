# case-convert

Split identifiers into words and convert between snake, kebab, camel, Pascal and screaming case.

```
rtly add github.com/rattlery/case-convert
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

Tested, not proved:

- `words` splits on separators, lower-to-upper changes and acronym ends, so `HTTPServer` is `http` and `server`.
- Each conversion is idempotent, and converting snake to camel and back returns the snake form for plain words.
- Output contains only the expected letters, digits and separator, with none leading, trailing or doubled.
- Non-ASCII letters pass through unchanged, and empty or separator-only input gives an empty result.

Licence: Apache-2.0.
