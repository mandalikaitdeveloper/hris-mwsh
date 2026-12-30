// Package company holds the basic record of a Company of the Group.
// Owns: companies. Depends on: nothing.
package company

// Service answers other modules about a Company. It has no operation of its own yet.
type Service struct{}

// New makes the service.
func New() *Service { return &Service{} }
