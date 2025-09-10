package main

import (
	"flag"
)

var inputFilename, outputFilename string

func cli() {
	flag.StringVar(&inputFilename, "i", "in.jpg", "input jpg file")
	flag.StringVar(&outputFilename, "o", "out.jpg", "output jpg file")

	flag.Parse()
}
