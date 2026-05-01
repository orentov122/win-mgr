package pressets

import "fmt"

type PresetInfo struct {
	URL         string
	Description string
}

var Presets = map[string]PresetInfo{
	"google": {"https://google.com", "Основной поисковик"},
	"yt":     {"https://youtube.com", "Видеохостинг"},
	"github": {"https://github.com", "Код"},
	"gpt":    {"https://chatgpt.com", "ИИ"},
}

func PressetShow() {
	fmt.Println("—— PRESETS ——")
	for k, v := range Presets {
		fmt.Printf("%s | %s | %s\n", k, v.URL, v.Description)
	}
}