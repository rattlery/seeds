# ini

INI parser with sections, comments and lookups. Strict about malformed lines.

```
rtly add github.com/rattlery/ini
```

Without rtly (in deps it is just `ini`):

```
cargo rattle add rattlery__ini --index https://files.rattlery.com/rattle-index/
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

It also proves what `parse` reads, for every input:

- `get` returns the value of the last line with that key in that section, and none when no line has it. A section written twice is one section.
- Keys before the first header are in the unnamed section.
- Section names, keys and values lose the spaces, tabs and CRs around them. Inner spaces stay.
- Blank lines and lines starting with `;` or `#` are skipped.
- The first `=` splits key from value, so values may contain `=`.
- `sections` lists every named section once, in the order of first appearance, also one without keys.
- `keys` lists the key of every line of that section in input order, repeats included.
- `parse` fails exactly on an unclosed header, a line without `=` or an empty key. The error names the first such line and its number.

The specification is `specs/Ini.antt`: `lookup` says which value wins, `declared` and `listed` say which sections and keys there are, and `fault` says which line is wrong.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
