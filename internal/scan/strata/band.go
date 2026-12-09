package strata

import (
	"os"
	"path/filepath"
)

// WalkDir walks a directory and returns aggregated band information.
// Bands are thickness-weighted by square root of size, clamped between min and max.
func WalkDir(root string, minThickness, maxThickness int) ([]band, error) {
	var bands []band

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if path == root {
			return nil
		}

		size := info.Size()
		// Thickness follows square root of size, clamped
		thickness := int(float64(size) * 0.01) // proportional scaling
		if thickness < minThickness {
			thickness = minThickness
		}
		if thickness > maxThickness {
			thickness = maxThickness
		}

		// Normalized to fill the pane - each band's width percentage
		bands = append(bands, band{
			path:      path,
			size:      size,
			thickness: thickness,
		})
		return nil
	})
	return bands, err
}

// band represents a single sediment band in the analyze screen.
type band struct {
	path      string
	size      int64
	thickness int // px, normalized percentage
}
