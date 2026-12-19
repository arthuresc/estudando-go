package main

import (
	"fmt"
	"strings"
	"unicode"
	// "myFirstGoProject/pacote"
)

func main() {
	
	var s string = "Ninja-Ninja-Black-down-desert-Ninja-desert"



	var resultado strings.Builder
  var validator bool = false
	for _, r := range s {
		
		if r != '-' && r != '_' && validator{
			resultado.WriteRune(unicode.ToUpper(r))
      validator = false
		}else if r != '-' && r != '_'{
			resultado.WriteRune(r)
      validator = false
		}else{
			validator = true
    }
	}
	var novoTexto string = resultado.String()

	fmt.Println(novoTexto)
	// return novoTexto

}

	