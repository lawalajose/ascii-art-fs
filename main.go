package main

import (
	"ascii-art-fs/internal"
	"fmt"
	"log"
	"os"
)

func main() {
	// Get the command-line argument.
	if len(os.Args) != 3 {
		log.Fatal("incomplete arguments")
	}

	sentence := os.Args[1]
	bannerFile := os.Args[2]

	result := internal.AsciiArtFs(sentence, bannerFile)
	fmt.Print(result)

}
