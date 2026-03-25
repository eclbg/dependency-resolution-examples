package main

import (
	"fmt"

	liba "github.com/example/lib-a"
	libb "github.com/example/lib-b"
)

func main() {
	fmt.Println(liba.Hello())
	fmt.Println(libb.Hello())
	fmt.Println("\nCheck go.sum or 'go list -m all' to see which version of x/text was selected!")
}
