package main

import (
	"fmt"
)

func main() {
	// var greet string = greet()
	greet := greet(Hindi)

	// var name string

	// fmt.Println("What is you name, good sir?:")
	// fmt.Scan(&name)

	fmt.Println(greet)

	// fmt.Println(greet + " Mister " + name + ".")
	// fmt.Printf("%s Mister %s.", greet, name)

}

type Language string

const (
	English    Language = "en"
	Hindi      Language = "hi"
	Marathi    Language = "mr"
	Punjabi    Language = "pa"
	Rajasthani Language = "raj"
	Gujarati   Language = "gu"
	Tamil      Language = "ta"
)

func greet(l Language) string {
	switch l {
	case English:
		return "Hello, World!"
	case Hindi:
		return "नमस्ते, दुनिया!"
	case Marathi:
		return "नमस्कार, जग!"
	case Punjabi:
		return "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!"
	case Rajasthani:
		return "राम राम, दुनिया!"
	case Gujarati:
		return "નમસ્તે, દુનિયા!"
	case Tamil:
		return "வணக்கம், உலகம்!"
	default:
		return ""
	}
}
