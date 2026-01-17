package main

import (
	"busca-por-ip/app"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Inicio da aplicação de linhas de comando")

	aplicacao := app.Gerar()

	if erro := aplicacao.Run(os.Args); erro != nil {
		fmt.Println("Erro ao executar a aplicação:", erro)
	}
}
