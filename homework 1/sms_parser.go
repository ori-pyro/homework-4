package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"regexp"
	"strings"
	"time"
)

var cardRegex = regexp.MustCompile(`\d{16}`)
var phoneRegex = regexp.MustCompile(`\+?\d{11}`)

type Request struct {
	Text string
}

type Result struct {
	Card  string
	Phone string
	Type  string
}

func parse(req Request) Result {
	log.Println("Processing: ", req.Text)
	
	r := Result{}
	
	if m := cardRegex.FindString(req.Text); m != "" {
		r.Card = m
	}
	if m := phoneRegex.FindString(req.Text); m != "" {
		r.Phone = m
	}
	
	lower := strings.ToLower(req.Text)
	if strings.Contains(lower, "заблоки") {
		r.Type = "block"
	} else if strings.Contains(lower, "разблоки") {
		r.Type = "unblock"
	} else {
		r.Type = "unknown"
	}
	
	// Сохраняем в файл для отчёта
	data := fmt.Sprintf("%v|%s|%s|%s\n", time.Now(), r.Card, r.Phone, r.Type)
	ioutil.WriteFile("/tmp/parsed.txt", []byte(data), 0644)
	
	return r
}

func main() {
	for {
		var text string
		fmt.Scanln(&text)
		res := parse(Request{Text: text})
		fmt.Printf("%+v\n", res)
	}
}