use std::{time::Instant,hint::black_box};
#[inline(never)]
fn sum(b:&[u8])->u64{let mut n=0u64;for &x in b{n+=x as u64;}n}
fn main(){
 let size:usize=std::env::args().nth(1).unwrap().parse().unwrap();
 let b:Vec<u8>=(0..2<<20).map(|i|(i*37+11)as u8).collect();
 let data=&b[..size];
 let mut sink=0u64;
 let start=Instant::now();
 for _ in 0..268435456/size {sink+=sum(black_box(data));}
 println!("{} {}",start.elapsed().as_nanos(),sink);
}
