package model

type Person struct {
	FirstName string
	LastName  string
	Phones    map[string]string
	Emails    map[string]string
	Note      string
}
