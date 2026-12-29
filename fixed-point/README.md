# fixed-point

Q16.16 fixed-point numbers with checked arithmetic that reports overflow.

```
rtly add github.com/rattlery/fixed-point
```

Without rtly (in deps it is just `fixed_point`):

```
cargo rattle add rattlery__fixed-point --index https://files.rattlery.com/rattle-index/
```

```rust
use fixed_point::Fixed;

fn main() {
    let a = Fixed::from_ratio(3, 2);
    let b = Fixed::from_int(4);
    match (a, b) {
        (Some(x), Some(y)) => match x.checked_mul(&y) {
            Some(p) => assert!(p.floor() == 6),
            None => {}
        },
        _ => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what every public function returns, for all inputs: add, subtract, multiply, divide and the constructors give the exact value, with multiply rounding to the nearest step (ties up), and divide and `from_ratio` toward zero, or `None` exactly on overflow or division by zero. `floor`, `ceil` and `round` (ties up) are the right integers for the number `raw / 2^16`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
