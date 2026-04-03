package main

import (
	"testing"
)

// func Example_main() {
// 	main()

// 	// Output:
// 	// Hello, World!
// 	// Hello, World! Mister.
// 	// Hello, World! Mister.
// }

func TestMain(t *testing.T) {
	// want := "Hello, World!"
	// got := greet(English)

	// want1 := "नमस्ते, दुनिया!"
	// got1 := greet(Hindi)

	// if got != want {
	// 	t.Errorf("want:%s, got:%s", want, got)
	// }

	// if got1 != want1 {
	// 	t.Errorf("want:%s, got:%s", want1, got1)
	// }

	// Using struct for table-driven-testing
	type test struct {
		lang language
		want string
	}

	var testTable = []test{
		{lang: English, want: "Hello, World!"},
		{lang: Hindi, want: "नमस्ते, दुनिया!"},
		{lang: Marathi, want: "नमस्कार, जग!"},
		{lang: Punjabi, want: "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!"},
		{lang: Rajasthani, want: "राम राम, दुनिया!"},
		{lang: Gujarati, want: "નમસ્તે, દુનિયા!"},
		{lang: Tamil, want: "வணக்கம், உலகம்!"},
		// {lang: "English", want: ""},
	}
	// testTable := Test{lang: English, want: "Hello, World!"}

	for _, tt := range testTable {
		// var te = language(English)
		// println(te)
		got := greet(tt.lang)
		if got != tt.want {
			t.Errorf("Expected: %q, Got: %q", tt.want, got)
		}
	}
}
