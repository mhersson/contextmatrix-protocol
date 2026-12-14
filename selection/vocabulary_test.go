package selection

import (
	"slices"
	"testing"
)

func TestTiersIsTheClosedSetWeakestFirst(t *testing.T) {
	want := []Tier{TierSimple, TierModerate, TierComplex, TierCritical}
	truthy(t, slices.Equal(want, Tiers()))

	got := Tiers()

	got[0] = "x"

	truthy(t, slices.Equal(want, Tiers()), "each call returns a fresh slice")
}
