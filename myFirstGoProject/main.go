package main

import (
	"fmt"
	// "myFirstGoProject/pacote"
)

func main() {
	// x := 10
	// f := 34
	// var y *int
	
	// fmt.Println(y)
	// doSome(y)
	/* 	m := map[string]int {
	"Pedro": 23,
	"Joao": 12,
	"Vinicius": 55,
	}
	// mF := make(map)
	
	m["Arthur"] = 32
	
	valor, ok := m["Joao"]
	
	fmt.Println(m, valor, ok)
	
	for k, v := range m {
	fmt.Println(k, v)
	} */
	
	// arr := [3]int{1,2,3}
	
	// slice := arr[:2]
	// slice[3] = 4
	
	// islaice := []int{1,2,3}
	
	// islaice[3] = 4
	
	// fmt.Println(slice)
	
	// slice := arr[1:4]
	
	// fmt.Println(slice)
	
	/* 
	1. percorrer a string
	2. construir o slice com o tamanho da metade do len da string e +1 caso seja impar (len(str) / 2 + len(str) % 2)
	3. percorrer o slice colando a concatenação das letras
	
	*/
	
	var str = "abc"
	var tamanho = len(str) / 2 + len(str) % 2
	var slice = make([]string, tamanho)
	var j = 0
	
	
	for i := 0; i <= len(slice); i++ {
		for {
			fmt.Println(j, i, len(str) , len(slice),"antes do if")
			if j + 1 < len(str) {
				fmt.Println("aqui")
				slice[i] = string(str[j]) + string(str[j])
				j += 2
				fmt.Println(slice)
				break
			}else{
				slice[i - 1] = string(str[j]) + "_"
				fmt.Println(j, i, slice, "else")
				break
			}
		}
	}
		
	
}
	
	/* func doSome(x *int) {
	*x = 100
	fmt.Println(x, *x, &x)
	} */ 
	