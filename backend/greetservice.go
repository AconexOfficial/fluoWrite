// Package backend contains the application's services.
package backend

// GreetService provides the starter greeting.
type GreetService struct{}

// Greet returns a greeting for name.
func (*GreetService) Greet(name string) string {
	return "Hello " + name + "!"
}
