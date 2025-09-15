package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"

	"golang.org/x/net/html"
)

type ParsedResult struct {
	name string
	link url.URL
	desc string
}

func main() {

	html_bytes, err := os.Open("./etc/sample.html")
	if err != nil {
		panic(err)
	}

	reader := bufio.NewReader(html_bytes)

	tokenizer := html.NewTokenizer(reader)
	for tag, _ := tokenizer.TagName(); tag != nil; tokenizer.Next() {
		fmt.Println(tag)
	}

}
