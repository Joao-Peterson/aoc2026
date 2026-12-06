package main

import (
	"bufio"
	"bytes"
	"log"
	"os"
)

func main() {
	file, ferr := os.OpenFile("./input.txt", os.O_RDONLY, os.ModePerm)
	if ferr != nil {
		log.Fatal(ferr)
	}
	defer file.Close()

	reader := bufio.NewScanner(file)

	// colors := "rgboyv"
	total := 0

	for reader.Scan() {
		barcode := reader.Text()
		var guess []byte
		guessSize := 1

		println("Barcode", barcode)

		for {
			println("Curren guess size", guessSize)
			guess = bytes.Repeat([]byte{'?'}, guessSize)

			// collpase
			validGuess := true
			for i, cb := range barcode {
				c := byte(cb)

				// only when barcode needs
				if c != '?' {
					// if both char
					if guess[i%len(guess)] != '?' {
						// on mismatch, break
						if guess[i%len(guess)] != c {
							validGuess = false
							break
						}
					} else { // collapse when guess is anything
						guess[i%len(guess)] = c
					}
				}
			}

			// found min
			if validGuess {
				total += len(guess)
				println("Min found", barcode, string(guess), len(guess))
				break
			}

			guessSize++
		}
	}

	println(total)
}
