package utils

import (
	"time"
)

// CalculateAge calculates the age based on the date of birth (DOB) and the current time.
func CalculateAge(dob time.Time) int {
	return CalculateAgeAt(dob, time.Now().UTC())
}

// CalculateAgeAt calculates the age based on the date of birth (DOB) and a target time.
// This allows for predictable unit testing of boundary conditions.
func CalculateAgeAt(dob time.Time, at time.Time) int {
	years := at.Year() - dob.Year()

	dobMonth := dob.Month()
	dobDay := dob.Day()

	// Handle leap year birthdays: if born on Feb 29 and target year is not a leap year,
	// their birthday is considered to be March 1.
	if dobMonth == time.February && dobDay == 29 && !isLeapYear(at.Year()) {
		dobMonth = time.March
		dobDay = 1
	}

	// Adjust age if the birthday hasn't occurred yet in the target year
	if at.Month() < dobMonth || (at.Month() == dobMonth && at.Day() < dobDay) {
		years--
	}

	if years < 0 {
		return 0
	}
	return years
}

// isLeapYear checks if a given year is a leap year.
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
