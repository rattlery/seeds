# json

A strict RFC 8259 JSON parser and compact printer.

```
rtly add github.com/rattlery/json
```

Without rtly (in deps it is just `json`):

```
cargo rattle add rattlery__json --index https://files.rattlery.com/rattle-index/
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what `parse` accepts. When it returns `Ok`, the whole input is one JSON text as RFC 8259 writes it (the grammar is in `specs/Json.antt`):

- One value, with only space, tab, line feed and carriage return around it.
- The value is `null`, `true`, `false`, a string, a number, an array or an object.
- A string is quoted. It holds no byte below 0x20, and each backslash starts one of the RFC's escapes.
- A number is an optional `-`, then `0` or digits that do not start with `0`, then an optional fraction and exponent.
- Arrays and objects have their commas, colons and closing brackets where the RFC puts them, with no trailing comma.
- Arrays and objects are nested at most 128 deep.

It also proves that a string survives printing and parsing. For any Rust string `s`, `Value::String(s).to_string()` puts `s` between quotes, escapes `"`, `\` and every byte below 0x20, and leaves all other bytes as they are. `parse` returns `Value::String(s)` for that text.

It also proves that the value `parse` returns is the one the text spells:

- `null`, `true` and `false` give those values.
- A string is its text with each escape replaced by what it stands for. An escaped surrogate pair becomes one character.
- An array holds the values of its elements, in order.
- An object holds its members, key and value, in the order of the text. Repeated keys are all kept.
- A number text gives a `Number`. Which `f64` it holds is not proved.

It also proves that some texts are never rejected. `parse` returns `Ok` for `null`, `true`, `false` and every number that `f64` reads as a finite value, with any whitespace around it.

`to_string` gives `null`, `true` and `false` for those values.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- That every other such text is accepted, such as strings, arrays and objects. Numbers too large for `f64` and unpaired surrogate escapes are rejected.
- The `f64` value of a number.
- Errors carry the byte offset of the fault.
- Print then parse gives the same value for numbers, arrays and objects.
- Printer output is compact.
- The printer never writes a surrogate pair escape.

Licence: Apache-2.0.
