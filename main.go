package main

import (
	"fmt"
)

func main() {
	// var greet string = greet()
	greet := greet(Gujarati)

	// var name string

	// fmt.Println("What is you name, good sir?:")
	// fmt.Scan(&name)

	fmt.Println(greet)

	// fmt.Println(greet + " Mister " + name + ".")
	// fmt.Printf("%s Mister %s.", greet, name)

}

type language string

const (
	English    language = "en"
	Hindi      language = "hi"
	Marathi    language = "mr"
	Punjabi    language = "pa"
	Rajasthani language = "raj"
	Gujarati   language = "gu"
	Tamil      language = "ta"
)

var phrasebook = map[language]string{
	English:    "Hello, World!",
	Hindi:      "नमस्ते, दुनिया!",
	Marathi:    "नमस्कार, जग!",
	Punjabi:    "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!",
	Rajasthani: "राम राम, दुनिया!",
	Gujarati:   "નમસ્તે, દુનિયા!",
	Tamil:      "வணக்கம், உலகம்!",
}

func greet(l language) string {
	greeting, ok := phrasebook[l]

	if !ok {
		return fmt.Sprintf("Language %q not found!", l)
	}
	return greeting
}
