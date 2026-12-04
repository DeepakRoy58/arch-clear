package plan

import (
	"arch-clear/internal/guard"
	"sort"
	"strings"
)

// Tier represents the risk tier of a plan item.
type Tier int

const (
	// TierSafe tier: items that regenerate themselves (caches, temp files).
	TierSafe Tier = iota
	// TierReview tier: harmless but not self-rebuilding (old sessions, stale installers).
	TierReview
	// TierRisk tier: packages and anything hard to reverse.
	TierRisk
)

// String returns the tier name.
func (t Tier) String() string {
	switch t {
	case TierSafe:
		return "safe"
	case TierReview:
		return "review"
	case TierRisk:
		return "risk"
	}
	return "unknown"
}

// TierFromString converts a string to a Tier.
func TierFromString(s string) (Tier, error) {
	switch s {
	case "safe":
		return TierSafe, nil
	case "review":
		return TierReview, nil
	case "risk":
		return TierRisk, nil
	default:
		return 0, fmt.Errorf("unknown tier %s", s)
	}
}

// Item represents a single item in a plan.
// Each item has a path, size, tier, and reason/description.
type Item struct {
	// Path is the filesystem path.
	Path string
	// Size in bytes.
	Size int64
	// Tier is the risk classification.
	Tier Tier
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
	// Plan hash for verification against the helper.
	Hash string
}

// Total returns the total size across all tiers.
func (p *Plan) Total() int64 {
	return p.SafeSize + p.ReviewSize + p.RiskSize
}

// GroupByTier groups items by their tier.
func GroupByTier(items []Item) map[Tier][]Item {
	groups := map[Tier][]Item{
		TierSafe:      {},
		TierReview:    {},
		TierRisk:      {},
	}
	for _, item := range items {
		groups[item.Tier] = append(groups[item.Tier], item)
	}
	return groups
}

// SortedGroups returns groups in priority order: Safe, Review, Risk.
func SortedGroups(groups map[Tier][]Item) [][]Item {
	order := []Tier{TierSafe, TierReview, TierRisk}
	result := make([][]Item, 0, len(order))
	for _, tier := range order {
		result = append(result, groups[tier])
	}
	return result
}

// PlanFromItems creates a Plan from a slice of items.
// It computes size totals and the plan hash.
func PlanFromItems(items []Item) *Plan {
	groups := GroupByTier(items)
	plan := &Plan{
		Items:      items,
		SafeSize:   guard.safeSizeFromGroups(groups, TierSafe),
		ReviewSize: guard.safeSizeFromGroups(groups, TierReview),
		RiskSize:   guard.safeSizeFromGroups(groups, TierRisk),
		TotalSize:  guard.safeSizeFromGroups(groups, TierSafe) + guard.safeSizeFromGroups(groups, TierReview) + guard.safeSizeFromGroups(groups, TierRisk),
	}
	hash := computeHash(plan)
	plan.Hash = hash
	return plan
}

// computeHash computes a deterministic hash of the plan.
// The helper verifies this hash before executing.
func computeHash(p *Plan) string {
	// Sort items by path for deterministic ordering
	items := make([]Item, len(p.Items))
	copy(items, p.Items)
	sort.Slice(items, func(i, j int) bool {
		return strings.Compare(items[i].Path, items[j].Path) < 0
	})

	// Create a canonical string key from items
	var key strings.Builder
	for _, item := range items {
		key.WriteString(item.Path)
		key.WriteString(":")
		key.WriteString(fmt.Sprintf("%d", item.Size))
		key.WriteString(item.Tier.String())
		key.WriteString("|")
	}

	// Compute a simple deterministic hash
	var h uint32
	data := []byte(key.String())
	for _, b := range data {
		h += uint32(b)
		h += h << 10
		h ^= h >> 6
	}
	h += h << 3
	h ^= h >> 11
	h += h << 15

	return fmt.Sprintf("%08x", h)
}

// safeSizeFromGroups computes the total size of items of a given tier from a groups map.
func safeSizeFromGroups(groups map[Tier][]Item, tier Tier) int64 {
	var s int64
	for _, item := range groups[tier] {
		s += item.Size
	}
	return s
}