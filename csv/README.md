# csv

RFC 4180 CSV parser and writer with quoted fields.

```
rtly add github.com/rattlery/csv
```

Without rtly (in deps it is just `csv`):

```
cargo rattle add rattlery__csv --index https://files.rattlery.com/rattle-index/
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

It also proves, for every input:

- `write` gives exactly the RFC 4180 text of the rows, quoting a field only where it holds a comma, quote or line break, or is the only field of its row and empty.
- `parse` gives the rows and fields of RFC 4180. Records end with LF or CRLF, the last one may have no line end and a trailing comma gives a final empty field.
- `parse` fails exactly on an unterminated quote, a quote inside an unquoted field or text after a closing quote, and a bare carriage return. The first such error wins. It never returns `BadUtf8`.
- `parse` of `write(rows)` returns `rows`, when every row has at least one field. A row without fields is written as a blank line, which reads as one empty field.

The specification is `specs/Csv.antt`: `read` says how a text is read and `written` how rows are written.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
