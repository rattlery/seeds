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

Proved: `write` gives exactly the RFC 4180 text of the rows, quoting a field only where needed. The two field readers that `parse` uses are proved too, and each reads back what the writer makes of a field.

Tested, not proved:

- `parse` of `write` returns the original rows, including empty fields, quotes, commas and line breaks inside fields.
- `parse` always ends.
- Quoted fields, doubled quotes, LF and CRLF record ends and a missing final newline are handled.
- A trailing comma gives a final empty field.
- Unterminated quotes, quotes inside unquoted fields, text after a closing quote and bare carriage returns are rejected.

Licence: Apache-2.0.
