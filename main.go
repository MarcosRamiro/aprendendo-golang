package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/marcosramiro/testego/fundamentos"
)

const (
	green = "\033[32m"
	reset = "\033[0m"
)

var bannerLines = []string{
	`    _                             _                _          ____       `,
	`   / \   _ __  _ __ ___ _ __   __| | ___ _ __   __| | ___    / ___| ___  `,
	`  / _ \ | '_ \| '__/ _ \ '_ \ / _` + "`" + ` |/ _ \ '_ \ / _` + "`" + ` |/ _ \  | |  _ / _ \ `,
	` / ___ \| |_) | | |  __/ | | | (_| |  __/ | | | (_| | (_) | | |_| | (_) |`,
	`/_/   \_\ .__/|_|  \___|_| |_|\__,_|\___|_| |_|\__,_|\___/   \____|\___/ `,
	`        |_|                                                              `,
}

func printBanner(version string) {
	fmt.Print(green)
	fmt.Println(strings.Join(bannerLines, "\n"))
	fmt.Print(reset)

	// Linha de rodapé no estilo Spring Boot
	fmt.Printf(" :: Aprendendo Go ::%s(%s)\n\n", strings.Repeat(" ", 40), version)
}

func main() {
	printBanner("v1.0.0")
	if err := fundamentos.RunGoroutines(); err != nil {
		log.Fatal(err)
	}
}
