package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type record struct {
	id     int64
	score  int64
	active bool
	tagLen int64
}

type parser struct {
	b   []byte
	pos int
}

func (p *parser) skipWS() {
	for p.pos < len(p.b) {
		c := p.b[p.pos]
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			p.pos++
		} else {
			break
		}
	}
}

func (p *parser) parseString() string {
	p.skipWS()
	if p.b[p.pos] != '"' {
		panic("expected quote")
	}
	p.pos++
	start := p.pos
	for p.b[p.pos] != '"' {
		p.pos++
	}
	s := string(p.b[start:p.pos])
	p.pos++
	return s
}

func (p *parser) parseInt() int64 {
	p.skipWS()
	neg := false
	if p.b[p.pos] == '-' {
		neg = true
		p.pos++
	}
	var v int64
	for p.pos < len(p.b) && p.b[p.pos] >= '0' && p.b[p.pos] <= '9' {
		v = v*10 + int64(p.b[p.pos]-'0')
		p.pos++
	}
	if neg {
		return -v
	}
	return v
}

func (p *parser) parseBool() bool {
	p.skipWS()
	if p.b[p.pos] == 't' {
		p.pos += 4
		return true
	}
	p.pos += 5
	return false
}

func parseRecords(data []byte) []record {
	p := parser{b: data}
	p.skipWS()
	if p.b[p.pos] != '[' {
		panic("expected [")
	}
	p.pos++
	var out []record
	for {
		p.skipWS()
		if p.b[p.pos] == ']' {
			p.pos++
			break
		}
		if p.b[p.pos] != '{' {
			panic("expected {")
		}
		p.pos++
		var r record
		for {
			key := p.parseString()
			p.skipWS()
			p.pos++ // ':'
			switch key {
			case "id":
				r.id = p.parseInt()
			case "score":
				r.score = p.parseInt()
			case "active":
				r.active = p.parseBool()
			case "tag":
				r.tagLen = int64(len(p.parseString()))
			}
			p.skipWS()
			if p.b[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.b[p.pos] == '}' {
				p.pos++
				break
			}
		}
		out = append(out, r)
		p.skipWS()
		if p.b[p.pos] == ',' {
			p.pos++
		}
	}
	return out
}

func buildInput(n int) []byte {
	var sb strings.Builder
	sb.Grow(n * 64)
	sb.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		active := "false"
		if i%3 == 0 {
			active = "true"
		}
		fmt.Fprintf(&sb, `{"id":%d,"score":%d,"active":%s,"tag":"item_%d"}`,
			i, (i*37+11)%10000-2500, active, i%97)
	}
	sb.WriteByte(']')
	return []byte(sb.String())
}

func main() {
	n := 5000
	if len(os.Args) > 1 {
		n, _ = strconv.Atoi(os.Args[1])
	}
	data := buildInput(n)
	start := time.Now()
	var total int64
	for iter := 0; iter < 20; iter++ {
		recs := parseRecords(data)
		for _, r := range recs {
			total += r.id + r.score + r.tagLen
			if r.active {
				total++
			}
		}
	}
	fmt.Printf("%d %d\n", time.Since(start).Nanoseconds(), total)
}
