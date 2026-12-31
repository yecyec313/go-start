package main

type ISony interface {
	print()
}

type Sony struct {
	Name string
	Age  int
}

func iSonyImpel() {
	var p ISony
	p = Sony{Name: "aasas", Age: 23}

	p.print()
	if s, ok := p.(Sony); ok {
		println(s.Name)
	}
}

func (sony Sony) print() {
	println("Hello", sony.Name)
}

func copyYar() {
	dst := make([]int, 1000)
	for i := range dst {
		dst[i] = i + 1 // 1, 2, ..., 1000
	}

	src := []int{1001, 1002, 1003, 1004, 1005, 1006, 1007, 1008, 1009, 1010}
	// دقت ده عنصر اول dst میشود 1001 تا 1010
	n := copy(dst, src)
	println(n)
}
