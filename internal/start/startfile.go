package start

import (
	"fmt"
	"os/exec"
	"strings"
)

var apps = map[string]string{
	"calc":   "calc",
	"chrome": "chrome",
	"idea64": "idea64",
}

func RunPrg(name string) {
	path, exists := apps[strings.ToLower(name)]
	if !exists {
		path = name
	}
	fmt.Println("Starting process:", path)
	err := exec.Command("cmd", "/c", "start", "", path).Start()
	if err != nil {
		fmt.Println("Не удалось запустить процесс:", err)
	}
}