package model

type ProjectRecord struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity string `json:"capacity"`
	Year     int    `json:"year"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
}
