package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	url = "https://causticabyss.bandcamp.com/merch"

	magicString = `<ol id="merch-grid"`
)

func main() {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Hit an error: ", err)
		return
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Hit an error: ", err)
		return
	}

	// fmt.Println(string(body))

	parts := strings.Split(string(body), magicString)
	if len(parts) > 0 {
		fmt.Println(parts[1])
	}
}
