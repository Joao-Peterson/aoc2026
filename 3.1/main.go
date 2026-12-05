package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, ferr := os.OpenFile("./input.txt", os.O_RDONLY, os.ModePerm)
	if ferr != nil {
		log.Fatal(ferr)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	trees := map[int]map[int]byte{}

	// build tree map
	i := 0
	eof := false
	for {
		line, rerr := reader.ReadString('\n')
		if rerr == io.EOF {
			eof = true
		} else if rerr != nil {
			log.Fatal(rerr)
		}

		line = strings.TrimSpace(line)

		trees[i] = map[int]byte{}
		j := 0
		for _, r := range line {
			trees[i][j] = byte(r)
			j++
		}

		i++
		if eof {
			break
		}
	}

	// find squares
	squares := 0
	for i := 0; i < len(trees); i++ {
		l := trees[i]

		for j1 := 0; j1 < len(l); j1++ {
			t1 := l[j1]

			// on tl
			if t1 == '#' {
				fmt.Printf("TL %d, %d\n", i, j1)

				for j2 := j1 + 1; j2 < len(l); j2++ {
					t2 := l[j2]
					// on tr
					if t2 == '#' {
						side := j2 - j1

						// check bl and br
						brow := trees[i+side]
						if brow[j1] == '#' && brow[j2] == '#' {
							squares++

							fmt.Printf("square tl (%d, %d) tr (%d, %d) bl (%d, %d) br (%d, %d)\n", i, j1, i, j2, i+side, j1, i+side, j2)
						}
					}
				}
			}
		}
	}

	println(squares)
}
