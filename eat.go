package main

import (
	"errors"
	"image"
	"image/jpeg"
	"os"

	"github.com/disintegration/imageorient"
)

func inputFile(inFilename string) (img image.Image, err error) {

	var pInFile *os.File
	pInFile, err = os.Open(inFilename)
	if err != nil {
		return
	}
	defer func() {
		err = errors.Join(err, pInFile.Close())
	}()

	img, _, err = imageorient.Decode(pInFile)
	if err != nil {
		return
	}

	return
}

func exifAutoTrans(inFilename, outFilename string) (err error) {

	var img image.Image
	img, err = inputFile(inFilename)
	if err != nil {
		return
	}

	var pOutFile *os.File
	pOutFile, err = os.Create(outFilename)
	if err != nil {
		return
	}
	defer func() {
		err = errors.Join(err, pOutFile.Close())
	}()

	err = jpeg.Encode(pOutFile, img, nil)
	if err != nil {
		return
	}

	return
}
