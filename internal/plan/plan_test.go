package plan

import (
	"strings"
	"testing"
)

func TestPlanHashIsStableAcrossItemOrder(t *testing.T) {
	first := PlanFromItems([]Item{
		{Path: "/cache/a", Size: 10, Tier: 0, Reason: "rebuildable"},
		{Path: "/cache/b", Size: 20, Tier: 1, Reason: "review"},
	})
	second := PlanFromItems([]Item{
		{Path: "/cache/b", Size: 20, Tier: 1, Reason: "review"},
		{Path: "/cache/a", Size: 10, Tier: 0, Reason: "rebuildable"},
	})

	firstHash, err := first.Hash()
	if err != nil {
		t.Fatalf("hash first plan: %v", err)
	}
	secondHash, err := second.Hash()
	if err != nil {
		t.Fatalf("hash second plan: %v", err)
	}
	if firstHash != secondHash {
		t.Fatalf("hashes differ for equivalent plans: %q != %q", firstHash, secondHash)
	}
}

func TestPlanHashChangesWhenAnItemChanges(t *testing.T) {
	original := PlanFromItems([]Item{{Path: "/cache/a", Size: 10, Tier: 0, Reason: "rebuildable"}})
	changed := PlanFromItems([]Item{{Path: "/cache/a", Size: 10, Tier: 0, Reason: "different reason"}})
	originalHash, err := original.Hash()
	if err != nil {
		t.Fatal(err)
	}
	changedHash, err := changed.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if originalHash == changedHash {
		t.Fatal("hash did not change when an item changed")
	}
}

func TestValidateRejectsInvalidPlans(t *testing.T) {
	valid := Item{Path: "/cache/a", Size: 10, Tier: 0, Reason: "rebuildable"}
	tests := []struct {
		name string
		plan *Plan
		want string
	}{
		{
			name: "negative size",
			plan: PlanFromItems([]Item{{Path: valid.Path, Size: -1, Tier: 0}}),
			want: "negative size",
		},
		{
			name: "unsupported tier",
			plan: PlanFromItems([]Item{{Path: valid.Path, Size: 1, Tier: 3}}),
			want: "unsupported tier",
		},
		{
			name: "duplicate path",
			plan: PlanFromItems([]Item{valid, valid}),
			want: "duplicates path",
		},
		{
			name: "relative path",
			plan: PlanFromItems([]Item{{Path: "cache/a", Size: 1, Tier: 0}}),
			want: "invalid path",
		},
		{
			name: "inconsistent totals",
			plan: &Plan{Items: []Item{valid}, TotalSize: 1, SafeSize: 1},
			want: "totals do not match",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.plan.Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Validate() error = %v, want text %q", err, test.want)
			}
		})
	}
}

func TestValidateRejectsSizeOverflow(t *testing.T) {
	p := PlanFromItems([]Item{
		{Path: "/cache/a", Size: maxInt64, Tier: 0},
		{Path: "/cache/b", Size: 1, Tier: 0},
	})
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "overflows int64") {
		t.Fatalf("Validate() error = %v, want overflow error", err)
	}
}
