package commands

import "fmt"

type CommandInfo struct {
	Action      string
	Description string
}

var commands = map[string]CommandInfo{
	"open":    {"open", "Открывает указанный сайт"},
	"start":   {"open", "Запускает процесс или приложение"},
	"help":    {"help", "Показывает этот список команд"},
	"exit":    {"exit", "Завершает работу программы"},
	"presset": {"presset", "Список быстрых ссылок"},
	"yt":      {"yt", "Поиск по YouTube"},
	"casino":  {"casino", "Казино игра"},
	"wherefile": {"wherefile", "Нахождение файла на пк"},
}

func Help() {
	fmt.Println("—— ДОСТУПНЫЕ КОМАНДЫ ——")
	for name, info := range commands {
		fmt.Printf("%-10s | %-10s | %s\n", name, info.Action, info.Description)
	}
	fmt.Println("———————————————————————")
}