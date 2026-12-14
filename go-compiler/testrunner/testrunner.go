package main

func main_() {
	val := 10
	for i := 0; i < val+1; i = i + 1 {
		writeOut1(i)
	}
	writeOut2(5, 8)

}

func writeOut1(v int) {
	asm2("WOUTF,1", v)
}

func writeOut2(v1 int, v2 int) {
	asm2("WOUTF,1", v1)
	asm2("WOUTF,2", v2)
}

func asm2(cmd string, v any) {
	// fmt.Printf("asm cmd: %v, value: %v\n", cmd, v)
	// i := 1
}
