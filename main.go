package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/adrium/goheif"
)

func main() {
	sizeRaw := flag.String("size", "", "Target size in MB or percentage (e.g., '2MB', '50%')")
	flag.Parse()

	if *sizeRaw == "" {
		fmt.Println("size is required")
		return
	}

	if flag.NArg() == 0 {
		fmt.Println("input is required")
		return
	}

	inputFilename := flag.Arg(0)

	if fileExt := filepath.Ext(inputFilename); fileExt != "" && !slices.Contains(supportedExtensions, fileExt) {
		fmt.Println("file extension not supported: ", fileExt)
		fmt.Println("only supported extensions are: ", strings.Join(supportedExtensions, ", "))
		return
	}

	var sizeBytes int64
	var err error

	if strings.HasSuffix(*sizeRaw, "MB") {
		sizeBytes, err = parseSizeBytes(*sizeRaw)
		if err != nil {
			fmt.Println(err)
			return
		}
	} else if strings.HasSuffix(*sizeRaw, "%") {
		sizeBytes, err = getSizePercentage(*sizeRaw, inputFilename)
		if err != nil {
			fmt.Println(err)
			return
		}
	} else {
		fmt.Println("invalid size")
		return
	}

	outputFilename := "out.jpg"
	b, err := compressImage(inputFilename, int(sizeBytes))
	if err != nil {
		fmt.Println(err)
		return
	}

	os.WriteFile(outputFilename, b, 0644)
}

var supportedExtensions = []string{".jpg", ".jpeg", ".png", ".heic"}

func parseSizeBytes(s string) (int64, error) {
	size, err := strconv.ParseInt(strings.TrimSuffix(s, "MB"), 10, 64)
	if err != nil {
		return 0, err
	}

	return size * 1024 * 1024, nil
}

func getSizePercentage(s string, filename string) (int64, error) {
	p, err := strconv.ParseInt(strings.TrimSuffix(s, "%"), 10, 64)
	if err != nil {
		return 0, err
	}

	if p <= 0 || p > 100 {
		return 0, fmt.Errorf("size percentage must be 1-100")
	}

	f, err := os.Stat(filename)
	if err != nil {
		return 0, err
	}

	return f.Size() * p / 100, nil
}

func compressImage(filename string, maxSizeBytes int) ([]byte, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var img image.Image
	if strings.HasSuffix(filename, ".png") {
		img, err = png.Decode(f)
	} else if strings.HasSuffix(filename, ".heic") {
		img, err = convertHeicToJpeg(filename)
	} else {
		img, _, err = image.Decode(f)
	}
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)
	quality := 100

	for {
		if quality <= 0 {
			return nil, fmt.Errorf("something went wrong")
		}

		buf.Reset()

		err = jpeg.Encode(buf, img, &jpeg.Options{Quality: quality})
		if err != nil {
			return nil, err
		}

		if buf.Len() <= maxSizeBytes {
			return buf.Bytes(), nil
		}

		quality -= 5
	}
}

func convertHeicToJpeg(filename string) (image.Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, err := goheif.Decode(file)
	if err != nil {
		return nil, err
	}

	return img, nil
}
