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

It also proves that the parts `parse` returns rebuild the input exactly with `format`, each cut at its own delimiter, and that `query_pairs` splits on `&` and the first `=`. Which inputs are rejected, and with which error, is only tested.

Licence: Apache-2.0.
