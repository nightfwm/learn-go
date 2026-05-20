package main

import "testing"

func assertCorrectMessage(t testing.TB, got string, want string) {
	t.Helper()

	if got != want {
		t.Errorf("Got:  %q, want t%q", got, want)
	}
}

func TestHello(t *testing.T) {
	t.Run("say hello to user", func(t *testing.T) {
		got := Hello("Gedeon", 0)
		want := "Hello, Gedeon"
		assertCorrectMessage(t, got, want)
	})

	t.Run("greet in spanish", func(t *testing.T) {
		got := Hello("Mylo", Spanish)
		want := "Hola, Mylo"
		assertCorrectMessage(t, got, want)
	})

	t.Run("greet in french", func(t *testing.T) {
		got := Hello("Jean", French)
		want := "Bonjour, Jean"
		assertCorrectMessage(t, got, want)
	})

	t.Run("empty name must be 'World'", func(t *testing.T) {
		got := Hello("", 0)
		want := "Hello, World"
		assertCorrectMessage(t, got, want)
	})
}
