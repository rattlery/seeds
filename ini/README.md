# ini

INI parser with sections, comments and lookups. Strict about malformed lines.

```
rtly add github.com/rattlery/ini
```

```rust
use ini::parse;

fn main() {
    match parse("name = demo\n[server]\nport = 8080\n") {
        Ok(doc) => {
            assert!(doc.get("", "name") == Some("demo"));
            assert!(doc.get("server", "port") == Some("8080"));
        }
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Keys before any header go into the unnamed section.
- Names and values are trimmed, values keep inner spaces and later duplicates win.
- `;` and `#` comment lines and blank lines are skipped, and CRLF line ends work.
- The first `=` splits key from value, so values may contain `=`.
- Unclosed headers, lines without `=` and empty keys are rejected with their line number.

Licence: Apache-2.0.
