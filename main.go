package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: program <text>")
		return
	}
	ou := os.Args[1]
	res := ApplyingFont(ou)
	fmt.Println(res)
}
