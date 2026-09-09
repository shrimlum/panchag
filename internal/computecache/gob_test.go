package computecache_test

import (
	"strings"
	"testing"

	"github.com/shrimlum/panchang/internal/computecache"
)

func TestGobCodecRejectsOversizedPayload(t *testing.T) {
	t.Parallel()
	var codec computecache.GobCodec
	huge := make([]byte, computecache.MaxGobBytes+1)
	var out string
	err := codec.Unmarshal(huge, &out)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "exceeds max") {
		t.Fatalf("err=%v", err)
	}
}

func TestGobCodecRoundTrip(t *testing.T) {
	t.Parallel()
	var codec computecache.GobCodec
	in := "hello"
	b, err := codec.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out string
	if err := codec.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("%q", out)
	}
}
