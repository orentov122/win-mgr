package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"cmdmgr/internal/pressets"
	"cmdmgr/internal/commands"
	"cmdmgr/internal/start"
	"cmdmgr/internal/browser"
	"cmdmgr/internal/minigames"
	"cmdmgr/internal/files"
)

func StartCli() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("—————————————————————————————————")
	fmt.Println("Enter your command:")

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if strings.ToLower(input) == "exit" {
			break
		}

		parts := strings.SplitN(input, " ", 2)
		method := strings.ToLower(parts[0])

		switch method {
		case "open", "opn", "открой", "открыть":
			if len(parts) > 1 {
				browser.SearchBrowser(parts[1])
			} else {
				fmt.Println("Error: No target specified")
			}
		case "start":
			if len(parts) > 1 {
				start.RunPrg(parts[1])
			} else {
				fmt.Println("Error: No target specified")
			}
		case "presset":
		   pressets.PressetShow()
		case "help":
			commands.Help()
		case "wherefile":
			files.FindFile(input)
		case "yt":
if len(parts) > 1 {
                browser.YtSearch(parts[1])
            } else {
                fmt.Println("Введите запрос для поиска на YouTube")
            }
	    case "casino":
			minigames.CasinoGame()
		default:
			fmt.Println("Error")
		}

		fmt.Println("Enter your command:")
	}
}
