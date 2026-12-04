package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type Track map[byte]map[byte]int

func buildTrack(trackString string) Track {
	track := Track{}

	for i := 0; i < len(trackString); i++ {
		o := trackString[i]
		track[o] = map[byte]int{}

		for j := 0; j < len(trackString); j++ {
			ti := (i + j) % len(trackString)
			t := trackString[ti]

			if o == t {
				track[o][t] = len(trackString)
			} else {
				track[o][t] = j
			}
		}
	}

	return track
}

func main() {

	file, ferr := os.OpenFile("./input.txt", os.O_RDONLY, os.ModePerm)
	if ferr != nil {
		log.Fatal(ferr)
	}
	defer file.Close()

	const trackString = "roygbv"

	track := buildTrack(trackString)
	reader := bufio.NewReader(file)

	current := byte('r')
	total := 0
	for {
		target, rerr := reader.ReadByte()
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			log.Fatal(rerr)
		}

		total += track[current][target]
		fmt.Printf("From %c to %c, %d -> %d\n", current, target, track[current][target], total)
		current = target
	}

	println("Total: ", total)
}
