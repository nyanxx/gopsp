package main

import (
	"fmt"
)

func main() {
	greeting := greet(language("gu"))
	fmt.Println(greeting)
}

type language string

var phrasebook = map[language]string{
	"en":  "Hello, World!",
	"hi":  "नमस्ते, दुनिया!",
	"mr":  "नमस्कार, जग!",
	"pa":  "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!",
	"raj": "राम राम, दुनिया!",
	"gu":  "નમસ્તે, દુનિયા!",
	"ta":  "வணக்கம், உலகம்!",
}

func greet(l language) string {
	greeting, ok := phrasebook[l]

	if !ok {
		return fmt.Sprintf("Language %q not found!", l)
	}
	return greeting
}
