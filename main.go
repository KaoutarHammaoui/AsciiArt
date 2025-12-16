package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("no enough args")
		return
	}
	ou := os.Args[1]
	for _, r := range ou {
		if !(r >= 32 && r <= 126) {
			fmt.Println("Input Non validee : les caracteres doivent etre en Ascii 32-126")
			return
		}
	}

	res := ApplyingFont(ou)
	fmt.Print(res)
}
