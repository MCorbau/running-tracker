package model

type Run struct {
	ID              int     `json:"id"`
	DistanceKm      float64 `json:"distance_km"`
	DurationSeconds int     `json:"duration_seconds"`
	Date            string  `json:"date"`
}
