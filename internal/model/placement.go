package model

// Placement records where a piece was placed on a specific sheet.
type Placement struct {
	PieceID  string  `json:"piece_id"`
	SheetID  string  `json:"sheet_id"`  // which stock sheet this was cut from
	SheetIdx int     `json:"sheet_idx"` // 0-indexed sheet instance number
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"` // degrees applied
	Mirrored bool    `json:"mirrored"`
}

// Remnant describes unused area on a sheet after cutting.
type Remnant struct {
	SheetIdx int          `json:"sheet_idx"`
	Polygon  [][2]float64 `json:"polygon"` // CCW vertices of the free region
	Area     float64      `json:"area"`
	LargestRect struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	} `json:"largest_rect"`
}
