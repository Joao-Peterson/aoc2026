package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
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
	moves := map[byte]int{}

	for {
		target, rerr := reader.ReadByte()
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			log.Fatal(rerr)
		}

		_, e := moves[target]
		if e {
			moves[target]++
		} else {
			moves[target] = 1
		}
	}

	remainingMoves := maps.Clone(moves)
	// delete(remainingMoves, current)
	for {
		// find furthest
		var farther byte = 0
		var fartherD int = 0
		for t, d := range track[current] {
			_, r := remainingMoves[t]
			if !r {
				continue
			}

			if d > fartherD {
				farther = t
				fartherD = d
			}
		}

		fmt.Printf("Current %c furthest %c distance %d\n", current, farther, fartherD)

		total += fartherD + len(trackString)*(moves[farther]-1)
		fmt.Printf("Moved %d to total %d\n", fartherD*moves[farther], total)

		// end current move
		delete(remainingMoves, farther)
		current = farther
		fmt.Printf("Remaining moves %d\n", len(remainingMoves))

		// consumed all
		if len(remainingMoves) == 0 {
			break
		}
	}

	// 9527
	println("Total: ", total)
}
