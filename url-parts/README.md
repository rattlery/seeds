# url-parts

Split a URL into scheme, userinfo, host, port, path, query and fragment, and put it back together.

```
rtly add github.com/rattlery/url-parts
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

Tested, not proved:

- `format` of `parse` returns the input text unchanged for a range of valid URLs.
- Scheme, userinfo, host, IPv6 host, port, path, query and fragment are split at the right places.
- Ports are 0 to 65535 with no leading zeros.
- Missing schemes, bad scheme characters, spaces and control bytes, empty or oversized ports and unclosed IPv6 brackets are rejected.
- `query_pairs` splits on `&` and the first `=`.

Licence: Apache-2.0.
