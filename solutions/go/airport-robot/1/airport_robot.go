package airportrobot

import "fmt"

// Greeter: Greeter is anything that can name its language and greet someone by name.
type Greeter interface {
	LanguageName() string
	Greet(name string) string
}

// Italian: Italian is a Greeter that speaks Italian.
type Italian struct{}

// Portuguese: Portuguese is a Greeter that speaks Italian.
type Portuguese struct{}

// LanguageName returns the name of the language.
func (language Italian) LanguageName() string {
	return "Italian"
}
func (language Portuguese) LanguageName() string {
	return "Portuguese"
}

// Greet (Italian): Greet returns an Italian greeting for the given name.
func (language Italian) Greet(name string) string {
	return fmt.Sprintf("Ciao %s!", name)
}
// Greet (Portuguese): Greet returns an Portuguese greeting for the given name.
func (language Portuguese) Greet(name string) string {
	return fmt.Sprintf("Olá %s!", name)
}

// SayHello: SayHello returns a message stating the greeter's language, followed by its greeting for the given name.
func SayHello(name string, greeter Greeter) string {
	return fmt.Sprintf("I can speak %s: %s", greeter.LanguageName(), greeter.Greet(name))
}