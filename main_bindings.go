//go:build bindings

package main

// Compilé seulement pour générer les liaisons JavaScript (make bindings) : main
// n'ouvre alors ni fenêtre ni données.
func init() { bindingsOnly = true }
