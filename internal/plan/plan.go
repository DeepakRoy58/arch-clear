package plan

import (
	"sort"
)

// Item represents a single item in a plan.
// Each item has a path, size, tier, and reason/description.
type Item struct {
	// Path is the filesystem path.
	Path string
	// Size in bytes.
	Size int64
	// Tier is the risk classification (0=Safe, 1=Review, 2=Risk).
	Tier int
	// Reason explains why this item is in this tier.
	Reason string
	// Description is a human-readable description.
	Description string
}

// Plan holds the complete set of reclaimable items, grouped by tier.
// The executor only ever runs a Plan. The UI and CLI share the same Plan code.
type Plan struct {
	// Items grouped by tier.
	Items []Item
	// Size totals per tier.
	SafeSize  int64
	ReviewSize int64
	RiskSize  int64
	// Total size across all tiers.
	TotalSize int64
}

// Total returns the total size across all tiers.
func (p *Plan) Total() int64 {
	return p.SafeSize + p.ReviewSize + p.RiskSize
}

// GroupByTier groups items by their tier.
func GroupByTier(items []Item) map[int][]Item {
	groups := map[int][]Item{
		0:      {}, // Safe
		1:      {}, // Review
		2:      {}, // Risk
	}
	for _, item := range items {
		groups[item.Tier] = append(groups[item.Tier], item)
	}
	return groups
}

// SortedGroups returns groups in priority order: Safe, Review, Risk.
func SortedGroups(groups map[int][]Item) [][]Item {
	order := []int{0, 1, 2}
	result := make([][]Item, 0, len(order))
	for _, tier := range order {
		result = append(result, groups[tier])
	}
	return result
}

// PlanFromItems creates a Plan from a slice of items.
// It computes size totals and assigns tiers.
func PlanFromItems(items []Item) *Plan {
	groups := GroupByTier(items)
	plan := &Plan{
		Items:     items,
		SafeSize:  0,
		ReviewSize: 0,
		RiskSize: 0,
		TotalSize: 0,
	}

	for _, item := range items {
		switch item.Tier {
		case 0: // Safe
			plan.SafeSize += item.Size
		case 1: // Review
			plan.ReviewSize += item.Size
		case 2: // Risk
			plan.RiskSize += item.Size
		}
		plan.TotalSize += item.Size
	}

	plan.Total = plan.SafeSize + plan.ReviewSize + plan.RiskSize
	return plan
}