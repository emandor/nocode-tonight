package model

import (
	"errors"
	"strings"
)

type ContactSubmission struct {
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
}

func (s *ContactSubmission) Normalize() {
	s.Name = strings.TrimSpace(s.Name)
	s.Email = strings.TrimSpace(strings.ToLower(s.Email))
	s.Phone = strings.TrimSpace(s.Phone)
	s.Company = strings.TrimSpace(s.Company)
	s.ServiceInterest = strings.TrimSpace(s.ServiceInterest)
	s.Message = strings.TrimSpace(s.Message)
	s.UsageType = strings.TrimSpace(s.UsageType)
	s.Capacity = strings.TrimSpace(s.Capacity)
	s.WaterSource = strings.TrimSpace(s.WaterSource)
	s.Timeline = strings.TrimSpace(s.Timeline)
}

func (s ContactSubmission) Validate() error {
	if s.Name == "" {
		return errors.New("name is required")
	}
	if s.Email == "" || !strings.Contains(s.Email, "@") {
		return errors.New("valid email is required")
	}
	if s.Phone == "" {
		return errors.New("phone is required")
	}
	if s.ServiceInterest == "" {
		return errors.New("service interest is required")
	}
	if s.Message == "" {
		return errors.New("message is required")
	}
	if len(s.Message) > 4000 {
		return errors.New("message is too long")
	}
	return nil
}
