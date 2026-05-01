package browser

import (
	"fmt"
	"os/exec"
	"strings"
	"cmdmgr/internal/pressets"
)

func SearchBrowser(target string) {
	target = strings.TrimSpace(target)
	lowTarget := strings.ToLower(target)

	if info, exists := pressets.Presets[lowTarget]; exists {
		target = info.URL
	}

	if !strings.HasPrefix(target, "http") && !strings.Contains(target, ".") {
		target = "https://www.youtube.com/results?search_query=" + strings.ReplaceAll(target, " ", "+")
	} else if !strings.HasPrefix(target, "http") {
		target = "https://" + target
	}

	OpenUrl(target)
}

func OpenUrl(url string) {
	err := exec.Command("cmd", "/c", "start", url).Start()
	if err != nil {
		fmt.Println("Error:", err)
	}
}
func YtSearch(input string) {
	query := strings.ReplaceAll(strings.TrimSpace(input), " ", "+")
	url := "https://www.youtube.com/results?search_query=" + query
	fmt.Println("Searching YouTube for:", input)
	OpenUrl(url)
}