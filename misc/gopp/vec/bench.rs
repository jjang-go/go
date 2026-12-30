use std::{hint::black_box, time::Instant};

#[inline(never)]
fn vec_add(c: &mut [f64], a: &[f64], b: &[f64]) {
    for i in 0..c.len() {
        c[i] = a[i] + b[i];
    }
}

#[inline(never)]
fn vec_mul(c: &mut [f64], a: &[f64], b: &[f64]) {
    for i in 0..c.len() {
        c[i] = a[i] * b[i];
    }
}

#[inline(never)]
fn vec_sum_i64(a: &[i64]) -> i64 {
    let mut s: i64 = 0;
    for &x in a {
        s = s.wrapping_add(x);
    }
    s
}

fn main() {
    let op = std::env::args().nth(1).unwrap();
    let n: usize = std::env::args().nth(2).unwrap().parse().unwrap();
    let iters = (4194304 / n).max(10);

    match op.as_str() {
        "vadd" | "vmul" => {
            let a: Vec<f64> = (0..n).map(|i| ((i * 17 + 3) % 1024) as f64 * 0.25).collect();
            let b: Vec<f64> = (0..n).map(|i| ((i * 31 + 7) % 1024) as f64 * 0.125).collect();
            let mut c = vec![0.0_f64; n];
            let start = Instant::now();
            let mut sink = 0.0_f64;
            for it in 0..iters {
                if op == "vadd" {
                    vec_add(black_box(c.as_mut_slice()), black_box(a.as_slice()), black_box(b.as_slice()));
                } else {
                    vec_mul(black_box(c.as_mut_slice()), black_box(a.as_slice()), black_box(b.as_slice()));
                }
                sink += c[it % n];
            }
            println!("{} {:.6}", start.elapsed().as_nanos(), sink);
        }
        "sumi64" => {
            let a: Vec<i64> = (0..n).map(|i| ((i * 37 + 11) % 10000) as i64 - 5000).collect();
            let start = Instant::now();
            let mut sink: i64 = 0;
            for _ in 0..iters {
                sink = sink.wrapping_add(vec_sum_i64(black_box(a.as_slice())));
            }
            println!("{} {}", start.elapsed().as_nanos(), sink);
        }
        _ => panic!("unknown op"),
    }
}
