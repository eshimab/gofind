// vim: ts=2 sw=2 sts=2 et

package main

import (
	"fmt"
	"gofind/internal/hello"
)

func main() {
	message := hello.Greet("Go Developer")
	fmt.Println(message)
}
