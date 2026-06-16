package models

import (
	"time"
)

// CalculateAge calculates the age based on date of birth
func CalculateAge(dob time.Time) int {
	today := time.Now()

	age := today.Year() - dob.Year()

	// Check if birthday has occurred this year
	if today.Month() < dob.Month() || (today.Month() == dob.Month() && today.Day() < dob.Day()) {
		age--
	}

	return age
}

// ToUserResponse converts a User to a UserResponse with calculated age
func (u *User) ToUserResponse() *UserResponse {
	return &UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.DOB.Format("2006-01-02"),
		Age:  CalculateAge(u.DOB),
	}
}
