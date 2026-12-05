package attribution

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestAllocateSumsToTotal(t *testing.T) {
	total := decimal.NewFromFloat(1000)
	got := Allocate(total, map[string]float64{"a": 3, "b": 1})

	sum := decimal.Zero
	for _, v := range got {
		sum = sum.Add(v)
	}
	if !sum.Equal(total) {
		t.Fatalf("allocated %s, want %s", sum, total)
	}
	if want := decimal.NewFromFloat(750); !got["a"].Equal(want) {
		t.Fatalf("namespace a = %s, want %s", got["a"], want)
	}
	if want := decimal.NewFromFloat(250); !got["b"].Equal(want) {
		t.Fatalf("namespace b = %s, want %s", got["b"], want)
	}
}

func TestAllocateEmptyWeightsGoToOverhead(t *testing.T) {
	total := decimal.NewFromFloat(42)
	got := Allocate(total, nil)
	if !got[OverheadBucket].Equal(total) {
		t.Fatalf("overhead = %s, want %s", got[OverheadBucket], total)
	}
}
