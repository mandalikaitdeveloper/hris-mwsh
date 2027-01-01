// Package employee holds the basic record of an Employee of a Company.
// Owns: employees. Depends on: nothing.
package employee

// Service answers other modules about an Employee. It has no operation of its own yet.
type Service struct{}

// New makes the service.
func New() *Service { return &Service{} }
