package main

import "fmt"

type ChosenLanguage int

const (
	_ = iota
	Spanish
	French
)

func LangGreeting(language ChosenLanguage) string {
	switch language {
	case Spanish:
		return "Hola, "
	case French:
		return "Bonjour, "
	default:
		return "Hello, "
	}
}

func Hello(name string, language ChosenLanguage) string {
	if name == "" {
		name = "World"
	}
	return LangGreeting(language) + name
}

func main() {
	fmt.Println(Hello("Gedeon", 0))
}
