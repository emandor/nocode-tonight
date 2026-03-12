package model

type ContactRecord struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Company         string `json:"company"`
	ServiceInterest string `json:"service_interest"`
	Message         string `json:"message"`
	UsageType       string `json:"usage_type"`
	Capacity        string `json:"capacity"`
	WaterSource     string `json:"water_source"`
	Timeline        string `json:"timeline"`
	CreatedAt       string `json:"created_at"`
}
