package task1

import (
	"fmt"
	"strings"
)

var depth int

func trace(name string) func() {
	fmt.Println(strings.Repeat("  ", depth) + "-> " + name)
	depth++

	return func() {
		depth--
		fmt.Println(strings.Repeat("  ", depth) + "<- " + name)
	}
}

func main() {
	//fmt.Println("fib(3) =", fib(3))
	//fmt.Println("status:", copyBook(7))
	//fmt.Println("status:", copyBook(0))
}
