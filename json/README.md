# json

A strict RFC 8259 JSON parser and compact printer.

    rtly add github.com/rattlery/json

```rust
use json::{parse, Value};

fn main() {
    match parse("{\"a\":[1,true,null]}") {
        Ok(v) => {
            let text = v.to_string();
            assert!(text == "{\"a\":[1,true,null]}");
        }
        Err(e) => {
            let at = e.offset;
            assert!(at < 100);
        }
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Parse accepts exactly the RFC 8259 grammar.
- Errors carry the byte offset of the fault.
- Nesting deeper than 128 is rejected.
- Print then parse gives the same value.
- Printer output is compact and escapes control characters.
- Object member order is preserved.

Licence: Apache-2.0.
