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
		description string
		lang        language
		want        string
	}

	const Bihari = language("bh")

	// I used slice of struct the book used maps.
	var testTable = []test{
		{
			/// Can we dynamically add "en" in place of "English" below as "English" is a const with "en" as value
			description: "English Language Greeting",
			lang:        English,
			want:        "Hello, World!",
		},
		{
			description: "Hindi Language Greeting",
			lang:        Hindi,
			want:        "नमस्ते, दुनिया!",
		},
		{
			description: "Marathi Language Greeting",
			lang:        Marathi,
			want:        "नमस्कार, जग!",
		},
		{
			description: "Punjabi Language Greeting",
			lang:        Punjabi,
			want:        "ਸਤ ਸ੍ਰੀ ਅਕਾਲ, ਦੁਨਿਆ!",
		},
		{
			description: "Rajasthani Language Greeting",
			lang:        Rajasthani,
			want:        "राम राम, दुनिया!",
		},
		{
			description: "Gujarati Language Greeting",
			lang:        Gujarati,
			want:        "નમસ્તે, દુનિયા!",
		},
		{
			description: "Tamil Language Greeting",
			lang:        Tamil,
			want:        "வணக்கம், உலகம்!",
		},
		{
			description: "Bihari Language Greeting",
			lang:        Bihari,
			want:        `Language "bh" not found!`,
		},
	}

	// testTable := Test{lang: English, want: "Hello, World!"}

	// Each test run in seperate subset and goroutine.
	for _, tt := range testTable {
		t.Run(tt.description, func(t *testing.T) {
			got := greet(tt.lang)
			if got != tt.want {
				t.Errorf("expected: %q, Got: %q", tt.want, got)
			}
		})
	}

}
