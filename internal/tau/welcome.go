package tau

import (
	"fmt"

	"github.com/fatih/color"
)

func Welcome(modulo string, versao string) {
	fmt.Println(" ___                 ")
	fmt.Println("/ __| __ _ __ _ _  _ ")
	fmt.Println("\\__ \\/ _` / _` | || |")
	fmt.Println("|___/\\__,_\\__, |\\_,_|")
	fmt.Println("	  |___/      ")
	fmt.Println("")
	fmt.Println("Módulo:", color.CyanString(modulo))
	fmt.Println("Versão:", color.RedString(versao))
	fmt.Println(color.GreenString("Hiragi Tecnologia da Informação - HTI"))
	fmt.Println("____________________________________________________")
	fmt.Println("")
}

func Console(success bool, message string) {
	var ln string
	if success {
		ln = fmt.Sprintf("[%s] - %s", color.GreenString("SUC"), message)
	} else {
		ln = fmt.Sprintf("[%s] - %s", color.RedString("ERR"), message)
	}
	fmt.Println(ln)
}
