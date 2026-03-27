package exfil

import (
	"strings"
	"testing"
)

func TestSplitAssembleRoundtrip(t *testing.T) {
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	png = append(png, make([]byte, 200)...)
	for i := range png {
		png[i] = byte(i)
	}
	chunks := SplitPayload(png)
	m := make(map[int][]byte)
	for i, c := range chunks {
		m[i] = c
	}
	out, err := AssembleFromChunks(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(png) {
		t.Fatalf("len in %d out %d", len(png), len(out))
	}
}

func TestParseBuildQueryName(t *testing.T) {
	zone := "exfil.local"
	session := "aabbccdd"
	raw := []byte{0, 0, 0, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	name := BuildQueryName(zone, session, 3, raw)
	if name == "" {
		t.Fatal("empty name")
	}
	s, seq, payload, ok := ParseQueryName(zone, name)
	if !ok {
		t.Fatal("parse failed")
	}
	if s != session || seq != 3 || string(payload) != string(raw) {
		t.Fatalf("got session=%q seq=%d payload=%x", s, seq, payload)
	}
}

func TestExpectedChunksMatchesSplit(t *testing.T) {
	for _, n := range []int{0, 1, 27, 28, 100, 500, 10000} {
		png := make([]byte, n)
		chunks := SplitPayload(png)
		var total uint32
		if n > 0 {
			total = uint32(n)
		}
		want := ExpectedNumChunks(total)
		if len(chunks) != want {
			t.Fatalf("n=%d want %d chunks got %d", n, want, len(chunks))
		}
	}
}

func TestSessionComplete(t *testing.T) {
	png := strings.Repeat("x", 100)
	chunks := SplitPayload([]byte(png))
	m := make(map[int][]byte)
	for i, c := range chunks {
		m[i] = c
	}
	if !SessionComplete(m) {
		t.Fatal("should be complete")
	}
	delete(m, len(m)-1)
	if SessionComplete(m) {
		t.Fatal("should be incomplete")
	}
}
