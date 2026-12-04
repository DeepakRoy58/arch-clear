package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
)

const maxInt64 = int64(1<<63 - 1)

// Item represents a single item in a plan.
type Item struct {
	Path        string
	Size        int64
	Tier        int
	Reason      string
	Description string
}

// Plan holds reclaimable items grouped by risk tier.
type Plan struct {
	Items      []Item
	SafeSize   int64
	ReviewSize int64
	RiskSize   int64
	TotalSize  int64
}

// Total returns the total size across all tiers.
func (p *Plan) Total() int64 {
	if p == nil {
		return 0
	}
	return p.SafeSize + p.ReviewSize + p.RiskSize
}

// Validate rejects malformed items, duplicate paths, and inconsistent or overflowing totals.
func (p *Plan) Validate() error {
	if p == nil {
		return errors.New("plan is nil")
	}

	seen := make(map[string]struct{}, len(p.Items))
	var safeSize, reviewSize, riskSize, totalSize int64
	for index, item := range p.Items {
		if !filepath.IsAbs(item.Path) || filepath.Clean(item.Path) != item.Path {
			return fmt.Errorf("item %d has an invalid path", index)
		}
		if item.Size < 0 {
			return fmt.Errorf("item %d has a negative size", index)
		}
		if _, exists := seen[item.Path]; exists {
			return fmt.Errorf("item %d duplicates path %q", index, item.Path)
		}
		seen[item.Path] = struct{}{}

		var err error
		switch item.Tier {
		case 0:
			safeSize, err = addSize(safeSize, item.Size)
		case 1:
			reviewSize, err = addSize(reviewSize, item.Size)
		case 2:
			riskSize, err = addSize(riskSize, item.Size)
		default:
			return fmt.Errorf("item %d has unsupported tier %d", index, item.Tier)
		}
		if err != nil {
			return fmt.Errorf("item %d: %w", index, err)
		}
		totalSize, err = addSize(totalSize, item.Size)
		if err != nil {
			return fmt.Errorf("item %d: %w", index, err)
		}
	}

	if p.SafeSize != safeSize || p.ReviewSize != reviewSize || p.RiskSize != riskSize || p.TotalSize != totalSize {
		return errors.New("plan totals do not match its items")
	}
	return nil
}

// Hash returns a stable SHA-256 digest of a validated plan.
func (p *Plan) Hash() (string, error) {
	if err := p.Validate(); err != nil {
		return "", err
	}

	items := append([]Item(nil), p.Items...)
	sort.Slice(items, func(i, j int) bool {
		left, right := items[i], items[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Tier != right.Tier {
			return left.Tier < right.Tier
		}
		if left.Size != right.Size {
			return left.Size < right.Size
		}
		if left.Reason != right.Reason {
			return left.Reason < right.Reason
		}
		return left.Description < right.Description
	})
	payload := struct {
		Version    int
		Items      []Item
		SafeSize   int64
		ReviewSize int64
		RiskSize   int64
		TotalSize  int64
	}{
		Version:    1,
		Items:      items,
		SafeSize:   p.SafeSize,
		ReviewSize: p.ReviewSize,
		RiskSize:   p.RiskSize,
		TotalSize:  p.TotalSize,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode plan for hashing: %w", err)
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

// GroupByTier groups items by their tier.
func GroupByTier(items []Item) map[int][]Item {
	groups := map[int][]Item{
		0: {},
		1: {},
		2: {},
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

// PlanFromItems creates a Plan from items and computes its size totals.
func PlanFromItems(items []Item) *Plan {
	p := &Plan{Items: items}
	for _, item := range items {
		switch item.Tier {
		case 0:
			p.SafeSize += item.Size
		case 1:
			p.ReviewSize += item.Size
		case 2:
			p.RiskSize += item.Size
		}
		p.TotalSize += item.Size
	}
	return p
}

func addSize(total, size int64) (int64, error) {
	if size > maxInt64-total {
		return 0, errors.New("size total overflows int64")
	}
	return total + size, nil
}
