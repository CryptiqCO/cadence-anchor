package cadence_test

import (
	"testing"

	"github.com/CryptiqCO/cadence-anchor/internal/cadence"
)

func TestAppendDeterministic(t *testing.T) {
	a := cadence.NewLedger("demo-seed")
	x := a.Append("alpha")
	b := cadence.NewLedger("demo-seed")
	y := b.Append("alpha")
	if x != y {
		t.Fatalf("expected deterministic heads, got %s vs %s", x, y)
	}
}

func TestTamperChangesHead(t *testing.T) {
	a := cadence.NewLedger("tamper")
	a.Append("first")
	h1 := a.HeadHex()
	b := cadence.NewLedger("tamper")
	b.Append("bogus")
	h2 := b.HeadHex()
	if h1 == h2 {
		t.Fatalf("expected differing heads after divergent appends")
	}
}

func TestMultipleAppendsExtendChain(t *testing.T) {
	ledger := cadence.NewLedger("multi")
	ledger.Append("one")
	first := ledger.HeadHex()
	ledger.Append("two")
	second := ledger.HeadHex()
	if first == second {
		t.Fatalf("expected head to advance across appends")
	}
}
