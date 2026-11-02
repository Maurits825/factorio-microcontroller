package main

func main() {
	val := 10
	for i := range val + 1 {
		writeOut1(i)
	}

	writeOut2(5, 8)
}

func writeOut1(v int) {
	asm("WOUTF,1", v)
}

func writeOut2(v1 int, v2 int) {
	asm("WOUTF,1", v1)
	asm("WOUTF,2", v2)
}
