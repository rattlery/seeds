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

It also proves what `parse` reads, for every input on which it returns:

- `get` returns the value of the last line with that key in that section, and none when no line has it. A section written twice is one section.
- Keys before the first header are in the unnamed section.
- Section names, keys and values lose the spaces, tabs and CRs around them. Inner spaces stay.
- Blank lines and lines starting with `;` or `#` are skipped.
- The first `=` splits key from value, so values may contain `=`.
- `parse` fails exactly on an unclosed header, a line without `=` or an empty key. The error names the first such line and its number.

The specification is `specs/Ini.antt`: `lookup` says which value wins and `fault` says which line is wrong.

It also proves that `sections` lists the non-empty section names the document holds and `keys` the keys it holds for a section.

Tested, not proved: which names and keys a document holds for a given input, and in what order, as `sections` and `keys` list them.

Licence: Apache-2.0.
