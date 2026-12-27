package main

import (
	"fmt"
	"net/http"
)

func add(a, b int) int {
	return a + b
}

func handler(w http.ResponseWriter, _ *http.Request) {
	_, _ = fmt.Fprint(w, add(2, 3))
}

func main() {
	fmt.Println(add(2, 3))
}
