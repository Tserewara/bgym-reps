package main

import "fmt"

// defaultRoles is what every account starts with.
func defaultRoles() []string {
	var roles []string
	for _, r := range []string{"read", "comment", "share"} {
		roles = append(roles, r)
	}
	return roles
}

// withRole returns the default roles plus the one this account was granted.
func withRole(base []string, role string) []string {
	return append(base, role)
}

func main() {
	base := defaultRoles()

	alice := withRole(base, "admin")
	ben := withRole(base, "viewer")

	fmt.Println("alice:", alice)
	fmt.Println("ben:  ", ben)
}
