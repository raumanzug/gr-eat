package main

import (
	"log"
)

func main() {
	cli()

	if err := exifAutoTrans(inputFilename, outputFilename); err != nil {
		log.Fatal(err)
	}
}
