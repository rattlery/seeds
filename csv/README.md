# csv

RFC 4180 CSV parser and writer with quoted fields.

```
rtly add github.com/rattlery/csv
```

```rust
use csv::{parse, write};

fn main() {
    match parse("a,\"b,c\"\n1,2\n") {
        Ok(rows) => {
            assert!(rows.len() == 2);
            assert!(rows[0][1] == "b,c");
            assert!(write(&rows) == "a,\"b,c\"\r\n1,2\r\n");
        }
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `parse` of `write` returns the original rows, including empty fields, quotes, commas and line breaks inside fields.
- Quoted fields, doubled quotes, LF and CRLF record ends and a missing final newline are handled.
- A trailing comma gives a final empty field.
- Unterminated quotes, quotes inside unquoted fields, text after a closing quote and bare carriage returns are rejected.

Licence: Apache-2.0.
