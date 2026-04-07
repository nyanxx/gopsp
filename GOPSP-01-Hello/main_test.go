package main

import (
	"fmt"
	"testing"
)

func Example_main() {
	fmt.Println(greet(language("en")))
	main()

	// Output:
	// Hello, World!
	// નમસ્તે, દુનિયા!
}

func TestMain(t *testing.T) {

	// Using struct for table-driven-testing
	type test struct {
		lang language
		want string
	}

	type description string
	var testTable = map[string]test{
		"English Language Greeting": {
			lang: "en",
			want: "Hello, World!",
		},
		"Hindi Language Greeting": {
			lang: "hi",
			want: "नमस्ते, दुनिया!",
		},
		"Marathi Language Greeting": {
			lang: "mr",
			want: "नमस्कार, जग!",
		},
		"Punjabi Language Greeting": {
			lang: "pa",
			want: "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!",
		},
		"Rajasthani Language Greeting": {
			lang: "raj",
			want: "राम राम, दुनिया!",
		},
		"Gujarati Language Greeting": {
			lang: "gu",
			want: "નમસ્તે, દુનિયા!",
		},
		"Tamil Language Greeting": {
			lang: "ta",
			want: "வணக்கம், உலகம்!",
		},
		"Bihari Language Greeting": {
			lang: "bh",
			want: `Language "bh" not found!`,
		},
	}

	// Each test run in seperate subset and goroutine.
	for description, tt := range testTable {
		t.Run(description, func(t *testing.T) {
			got := greet(tt.lang)
			if got != tt.want {
				t.Errorf("expected: %q, Got: %q", tt.want, got)
			}
		})
	}

}
