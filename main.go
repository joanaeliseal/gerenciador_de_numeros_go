package main

import "fmt"

func adicionarNumero(numeros *[]int) {
	var num int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scanln(&num)
	*numeros = append(*numeros, num)
}

func listarNumeros(numeros []int) {
	if len(numeros) == 0 {
		fmt.Println("Nenhum número adicionado.")
		return
	}
	for i, v := range numeros {
		fmt.Println(i, ":", v)
	}
}

func removerIndice(numeros *[]int) {
	var indice int
	fmt.Print("Digite o índice do número a ser removido: ")
	fmt.Scanln(&indice)
	if indice < 0 || indice >= len(*numeros) {
		fmt.Println("Índice inválido.")
		return
	}
	*numeros = append((*numeros)[:indice], (*numeros)[indice+1:]...)

}

func estatisticas(numeros []int) (int, int, float64) {
	if len(numeros) == 0 {
		return 0, 0, 0.0
	}

	min := numeros[0]
	max := numeros[0]
	soma := 0

	for _, v := range numeros {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		soma += v
	}

	media := float64(soma) / float64(len(numeros))
	return min, max, media
}

func divisaoSegura(a, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não é permitida")
	}
	return float64(a) / float64(b), nil
}

func limparLista(numeros *[]int) {
	*numeros = []int{}
}

func main() {
	numeros := []int{}
	opcao := -1

	for opcao != 0 {
		fmt.Println("\n1) Adicionar número")
		fmt.Println("2) Listar números")
		fmt.Println("3) Remover número por índice")
		fmt.Println("4) Estatísticas (mínimo, máximo, média)")
		fmt.Println("5) Divisão segura")
		fmt.Println("6) Limpar lista")
		fmt.Println("0) Sair")
		fmt.Print("Escolha uma opção: ")
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			adicionarNumero(&numeros)
		case 2:
			listarNumeros(numeros)
		case 3:
			removerIndice(&numeros)
		case 4:
			min, max, media := estatisticas(numeros)
			fmt.Println("Mínimo:", min)
			fmt.Println("Máximo:", max)
			fmt.Println("Média:", media)
		case 5:
			var a, b int
			fmt.Print("Digite o primeiro número: ")
			fmt.Scanln(&a)
			fmt.Print("Digite o segundo número: ")
			fmt.Scanln(&b)

			resultado, err := divisaoSegura(a, b)

			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Printf("Resultado da divisão: %.2f\n", resultado)
			}

		case 6:
			limparLista(&numeros)

		case 0:
			fmt.Println("Saindo...")

		default:
			fmt.Println("Opção inválida. Tente novamente.")
		}
	}
}
