package main

import (
	"fmt"
	"strings"
)

func main() {
	websites := map[string]string{
		"google": "https://www.google.com",
		"amazon": "https://www.aws.com",
	}

	fmt.Println(websites["google"])

	websites["facebook"] = "https://www.facebook.com"
	delete(websites, "amazon")

	fmt.Println(websites)

	rates := []float64{3.5, 4.0, 4.5}

	for idx, rate := range rates {
		fmt.Printf("Judge %d: %.1f\n", idx+1, rate)
	}

	for website, url := range websites {
		fmt.Printf("%s: %s\n", strings.ToUpper(website), url)
	}
}
