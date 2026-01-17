package app

import (
	"net"

	"github.com/urfave/cli"
)

// Gerar cria a aplicação de linha de comando
func Gerar() *cli.App {
	app := cli.NewApp()
	app.Name = "buscaporipgolang"
	app.Usage = "Uma aplicação de linha de comando para buscar informações de um endereço IP"

	flags := []cli.Flag{
		cli.StringFlag{
			Name:  "host",
			Value: "devbook.com.br",
		},
	}

	app.Commands = []cli.Command{
		{
			Name:   "ip",
			Usage:  "Realiza a busca do IP",
			Flags:  flags,
			Action: buscarIP,
		},
		{
			Name:   "servidor",
			Usage:  "Realiza a busca do servidor",
			Flags:  flags,
			Action: buscarServidor,
		},
	}

	return app
}

func buscarIP(c *cli.Context) {
	host := c.String("host")

	ips, erro := net.LookupIP(host)
	if erro != nil {
		println("Erro ao buscar o IP:", erro.Error())
		return
	}

	for _, ip := range ips {
		println("IP encontrado:", ip.String())
	}
}

func buscarServidor(c *cli.Context) {
	host := c.String("host")

	servidores, erro := net.LookupNS(host)

	if erro != nil {
		print("Erro ao buscar servidor:", erro.Error())
		return
	}

	for _, servidor := range servidores {
		println("Servidor encontrado:", servidor.Host)
	}
}
