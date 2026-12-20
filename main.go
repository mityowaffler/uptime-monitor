package main

import (
	"fmt"
	"net/http"
)

func main() {
	websites := []string{
		"https://www.google.com",
		"https://www.github.com",
		"https://www.pornhub.com",
		"https://this-site-does-not-exist-12345.com",
	} // vutre vuv funkciq ne se deklarira pulniq type za ulesnenie

	for _, url := range websites {
		response, err := http.Get(url)

		if err != nil {
			fmt.Println("URL DOWN: ", url)
			continue
		}

		response.Body.Close()

		if response.StatusCode == 200 {
			fmt.Println("URL UP: " , url)
		} else {
			fmt.Println("ISSUE: " , url, "Status: " , response.StatusCode)
		}
	}
	
}