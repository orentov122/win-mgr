package install

import (
	"fmt"
	"net/http"
)

func Firefox() {
	resp, err := http.Get("https://download.mozilla.org/?product=firefox-stub&os=win&lang=ru&attribution_code=c291cmNlPXd3dy5tb3ppbGxhLm9yZyZtZWRpdW09cmVmZXJyYWwmY2FtcGFpZ249bTI0LWhvbWVwYWdlJmNvbnRlbnQ9KG5vdCBzZXQpJmV4cGVyaW1lbnQ9KG5vdCBzZXQpJnZhcmlhdGlvbj0obm90IHNldCkmdWE9ZmlyZWZveCZjbGllbnRfaWRfZ2E0PTE2NjE3Njk1NTAuMTc3NzU3MDczNSZzZXNzaW9uX2lkPTU0OTkxMjI4NzAmZGxzb3VyY2U9Znhkb3Rjb20.&attribution_sig=10682327ebed097467cca0e6e846030cc4b09b6ce000540d889b9c0b3483fc57")
	if err != nil {
  fmt.Println(err)
	}
	defer resp.Body.Close()
}
func Chrome() {
	resp, err := http.Get("https://dl.google.com/chrome/install/latest/chrome_installer.exe")
	if err != nil {
  fmt.Println(err)
	}
	defer resp.Body.Close()
}