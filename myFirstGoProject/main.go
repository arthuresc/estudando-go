package main

import (
	"fmt"
	"os"
	// "myFirstGoProject/pacote"
)

func main() {
	// fmt.Println("Hello World!")
	// fmt.Println(pacote.Foo)
	// fmt.Println(pacote.bar) Erro por culpa do bar ser letra minuscula
	// fmt.Println(pacote.Bar) // Não da erro pq o nome é publico, ou seja, com letra maiuscula

	// fmt.Println(somar(3, 4))

/* 	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}  */
	/* i := 0
	for {
		if i > 5 {
			break
		} else {
			fmt.Println(i)
			i++
		}
	} */

/* 	arr := [10]int{1,2,3,4,5,6,7,8,9,10}
	for _, el := range arr {
		fmt.Println(el)
	} */

/* 	for range 10 {
		
	} */

	// if

	/* if 1 < 2 {
		fmt.Println("1 é menor que 2")
	} */

	// do(1)
	x := doDefer()
	
	fmt.Println(x)
}
func doDefer() int {
	file, err := os.Open("foo.txt")
	defer fmt.Println("world")
	fmt.Println("Hello")
	return 10
}


/* func do(num int) {
	switch num {
	case 1:
		fmt.Println(1)
		fallthrough
	case 2:
		fmt.Println(2)
	case 3:
		fmt.Println(3)
	case 4:
		fmt.Println(4)
	default:
		fmt.Println("Final")
	}
} */




/* func somar(a, b int) int {
	return a + b
} */

/* func dividir(a,b int) (res int, rem int) {
	// res := a/b //declarando variavel :=
	res = a/b //alterando variavel =
	// rem := a%b // declarando variavel :=
	rem = a%b // alterando variavel =

	return res, rem
} */

// var arr = [3]int{1,2,3}
