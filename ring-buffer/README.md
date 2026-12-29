# ring-buffer

A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item.

```
rtly add github.com/rattlery/ring-buffer
```

Without rtly (in deps it is just `ring_buffer`):

```
cargo rattle add rattlery__ring-buffer --index https://files.rattlery.com/rattle-index/
```

```rust
use ring_buffer::RingBuffer;

fn main() {
    let mut rb: RingBuffer<u32> = RingBuffer::new(2);
    rb.push(1);
    rb.push(2);
    let evicted = rb.push(3);
    assert!(evicted == Some(1));
    assert!(rb.get(0) == Some(&2));
    assert!(rb.len() == 2);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that the buffer acts as a plain sequence of at most `capacity` items, oldest first: `push` adds at the end and, when full, returns and drops the oldest, `pop_front` takes the oldest, `get`, `front`, `back` and `iter` read by position, `len` counts the items and `clear` empties it.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Licence: Apache-2.0.
