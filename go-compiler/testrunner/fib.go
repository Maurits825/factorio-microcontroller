package main

func main() {
	r := fib(7)
	asm("WOUTF,1", r)
	asm("HALT", 0) //TODO need ret statments at end of fn...
}

func fib(n int) int {
	if n <= 1 {
		return n
	}

	r := fib(n-1) + fib(n-2)
	return r
}
