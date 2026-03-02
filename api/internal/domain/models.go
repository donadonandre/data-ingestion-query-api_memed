package domain

import "encoding/json"

type SegmentationRow struct {
	Type string
	Name string
	Data []byte
}

type UserSegmentationsResponse struct {
	UserID        int                           `json:"user_id"`
	Segmentations map[string][]SegmentationItem `json:"segmentations"`
}

type SegmentationItem struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}
