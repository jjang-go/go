use std::{hint::black_box, time::Instant};

struct Record {
    id: i64,
    score: i64,
    active: bool,
    tag_len: i64,
}

struct Parser<'a> {
    b: &'a [u8],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn skip_ws(&mut self) {
        while self.pos < self.b.len() {
            match self.b[self.pos] {
                b' ' | b'\n' | b'\r' | b'\t' => self.pos += 1,
                _ => break,
            }
        }
    }

    fn parse_string(&mut self) -> String {
        self.skip_ws();
        assert_eq!(self.b[self.pos], b'"');
        self.pos += 1;
        let start = self.pos;
        while self.b[self.pos] != b'"' {
            self.pos += 1;
        }
        let s = String::from_utf8(self.b[start..self.pos].to_vec()).unwrap();
        self.pos += 1;
        s
    }

    fn parse_int(&mut self) -> i64 {
        self.skip_ws();
        let neg = if self.b[self.pos] == b'-' {
            self.pos += 1;
            true
        } else {
            false
        };
        let mut v: i64 = 0;
        while self.pos < self.b.len() && self.b[self.pos].is_ascii_digit() {
            v = v * 10 + (self.b[self.pos] - b'0') as i64;
            self.pos += 1;
        }
        if neg { -v } else { v }
    }

    fn parse_bool(&mut self) -> bool {
        self.skip_ws();
        if self.b[self.pos] == b't' {
            self.pos += 4;
            true
        } else {
            self.pos += 5;
            false
        }
    }
}

fn parse_records(data: &[u8]) -> Vec<Record> {
    let mut p = Parser { b: data, pos: 0 };
    p.skip_ws();
    assert_eq!(p.b[p.pos], b'[');
    p.pos += 1;
    let mut out = Vec::new();
    loop {
        p.skip_ws();
        if p.b[p.pos] == b']' {
            p.pos += 1;
            break;
        }
        assert_eq!(p.b[p.pos], b'{');
        p.pos += 1;
        let mut r = Record { id: 0, score: 0, active: false, tag_len: 0 };
        loop {
            let key = p.parse_string();
            p.skip_ws();
            p.pos += 1; // ':'
            match key.as_str() {
                "id" => r.id = p.parse_int(),
                "score" => r.score = p.parse_int(),
                "active" => r.active = p.parse_bool(),
                "tag" => r.tag_len = p.parse_string().len() as i64,
                _ => {}
            }
            p.skip_ws();
            if p.b[p.pos] == b',' {
                p.pos += 1;
                continue;
            }
            if p.b[p.pos] == b'}' {
                p.pos += 1;
                break;
            }
        }
        out.push(r);
        p.skip_ws();
        if p.b[p.pos] == b',' {
            p.pos += 1;
        }
    }
    out
}

fn build_input(n: usize) -> Vec<u8> {
    let mut s = String::with_capacity(n * 64);
    s.push('[');
    for i in 0..n {
        if i > 0 {
            s.push(',');
        }
        let active = if i % 3 == 0 { "true" } else { "false" };
        let score = ((i * 37 + 11) % 10000) as i64 - 2500;
        s.push_str(&format!(
            "{{\"id\":{},\"score\":{},\"active\":{},\"tag\":\"item_{}\"}}",
            i, score, active, i % 97
        ));
    }
    s.push(']');
    s.into_bytes()
}

fn main() {
    let n: usize = std::env::args().nth(1).and_then(|s| s.parse().ok()).unwrap_or(5000);
    let data = build_input(n);
    let start = Instant::now();
    let mut total: i64 = 0;
    for _ in 0..20 {
        let recs = parse_records(black_box(data.as_slice()));
        for r in &recs {
            total += r.id + r.score + r.tag_len;
            if r.active {
                total += 1;
            }
        }
    }
    println!("{} {}", start.elapsed().as_nanos(), total);
}
