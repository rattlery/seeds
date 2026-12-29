# url-parts

Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together.

```
rtly add github.com/rattlery/url-parts
```

Without rtly (in deps it is just `url_parts`):

```
cargo rattle add rattlery__url-parts --index https://files.rattlery.com/rattle-index/
```

```rust
use url_parts::parse;

fn main() {
    match parse("https://user@example.com:8080/a/b?x=1#top") {
        Ok(u) => {
            assert!(u.scheme == "https");
            assert!(u.host == "example.com");
            assert!(u.port == Some(8080));
            assert!(u.path == "/a/b");
            assert!(u.format() == "https://user@example.com:8080/a/b?x=1#top");
        }
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what the functions return:

- When `parse` returns `Ok`, the input is exactly the parts written in order: scheme, `://`, userinfo and `@`, host, `:` and port, path, `?` and query, `#` and fragment.
- The input of such a parse has no ASCII space or control byte. The scheme starts with a letter, followed by letters, digits, `+`, `-` and `.`. Userinfo has no `/`, `?` or `#`. The host may be empty. If it starts with `[`, it has one `]`, at its very end, and no `@`. Otherwise it has no `@` or `:`. Either way it has no `/`, `?` or `#`. The path is empty or starts with `/` and has no `?` or `#`. The query has no `#`.
- A port is at most 65535 and its digits in the input are the number's own, with no leading zeros.
- `format` writes the parts in that order, so `format` of what `parse` returns is the input.
- `query_pairs` splits on every `&`, skips empty pieces and splits each piece at its first `=`.
- `parse` returns `Err` only when the input cannot be written that way, so it accepts every URL of that shape. The shape is written down in `specs/Url.antt`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved: which error `parse` returns.

Licence: Apache-2.0.
