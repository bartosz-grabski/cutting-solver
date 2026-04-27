package geometry

import "github.com/tidwall/rtree"

// SpatialIndex wraps tidwall/rtree for 2D bounding-box spatial queries.
type SpatialIndex struct {
	tree rtree.RTreeG[string]
}

// Insert adds an item with the given axis-aligned bounding box [minX, minY, maxX, maxY].
func (idx *SpatialIndex) Insert(id string, bbox [4]float64) {
	min := [2]float64{bbox[0], bbox[1]}
	max := [2]float64{bbox[2], bbox[3]}
	idx.tree.Insert(min, max, id)
}

// Delete removes an item.
func (idx *SpatialIndex) Delete(id string, bbox [4]float64) {
	min := [2]float64{bbox[0], bbox[1]}
	max := [2]float64{bbox[2], bbox[3]}
	idx.tree.Delete(min, max, id)
}

// Search returns all item IDs whose bounding boxes overlap the query bbox.
func (idx *SpatialIndex) Search(bbox [4]float64) []string {
	min := [2]float64{bbox[0], bbox[1]}
	max := [2]float64{bbox[2], bbox[3]}
	var results []string
	idx.tree.Search(min, max, func(min, max [2]float64, id string) bool {
		results = append(results, id)
		return true
	})
	return results
}

// Len returns the number of items in the index.
func (idx *SpatialIndex) Len() int {
	return idx.tree.Len()
}
