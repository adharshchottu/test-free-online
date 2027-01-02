//go:build !js

package main

// Lets `go test` and `go vet` run outside the browser. The real entry point is main_js.go.
func main() {}
