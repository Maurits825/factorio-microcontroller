package main

import "fmt"

func asm(cmd string, v any) {
	fmt.Printf("asm cmd: %q, value: %v\n", cmd, v)
}
