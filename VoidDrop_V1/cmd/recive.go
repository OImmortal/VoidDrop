/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	service "VoidDrop_V1/Service"
	view "VoidDrop_V1/View"
	"fmt"

	"github.com/spf13/cobra"
)

// reciveCmd represents the recive command
var reciveCmd = &cobra.Command{
	Use:   "recive",
	Short: "Utilizado para receber o arquivo",
	Long:  ``,
	Run:   executeRecive,
}

var (
	codeRoom string
)

func init() {
	rootCmd.AddCommand(reciveCmd)
	reciveCmd.Flags().StringVarP(&codeRoom, "room", "r", "", "Informar codigo da sala criada")
}

func executeRecive(cmd *cobra.Command, args []string) {
	view.ClearTerminal()
	view.ShowLogo()

	if codeRoom == "" {
		view.Show(view.ToneAlert, "Código obrigatório",
			view.Line{Value: "Informe a sala com -r <codigo>."},
			view.Line{Value: "Exemplo: voiddrop recive -r AB12"},
		)
		return
	}

	connection := service.WebSocketConnection{}

	connection.Connect("127.0.0.1:8080", "VoidDrop")
	defer connection.Close()

	connection.SendJoin(codeRoom)

	go connection.ReciveMensage(service.Reciver)

	fmt.Scanln()
}
