# ring-buffer

A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item.

Install: `rtly add github.com/rattlery/ring-buffer`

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

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

It also proves every operation except iteration against a plain sequence with a capacity: `push` adds at the end and, when full, evicts and returns the oldest item, and `pop_front`, `get`, `front`, `back`, `len` and `clear` agree with that sequence. Iteration is tested, not proved.

Licence: Apache-2.0.
