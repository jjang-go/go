use std::{hint::black_box, time::Instant};

#[inline(never)]
fn sum(bytes: &[u8]) -> u64 {
    let mut total = 0;
    for &byte in bytes {
        total += byte as u64;
    }
    total
}

fn main() {
    let size: usize = std::env::args().nth(1).unwrap().parse().unwrap();
    let data: Vec<u8> = (0..size).map(|i| (i * 37 + 11) as u8).collect();
    let iterations = (67108864 / size).min(2000000);
    let mut sink = 0;
    let start = Instant::now();
    for _ in 0..iterations {
        sink += sum(black_box(data.as_slice()));
    }
    println!("{} {}", start.elapsed().as_nanos(), sink);
}
