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

	// find TL
	squares := 0
	for i := 0; i < len(trees); i++ {
		l := trees[i]

		for j := 0; j < len(l); j++ {
			t1 := l[j]

			// on tl
			if t1 == '#' {
				fmt.Printf("TL %d, %d\n", i, j)

				// find TR
				for i2 := i; i2 < len(trees); i2++ {
					l2 := trees[i2]

					for j2 := j + 1; j2 < len(l2); j2++ {
						t2 := l2[j2]

						// fmt.Printf("checking %d, %d\n", i2, j2)

						// on tr
						if t2 == '#' {
							sidex := j2 - j
							sidey := i2 - i
							// fmt.Printf("possible bl (%d, %d) br (%d, %d)\n", i+sidex, j-sidey, i2+sidex, j2-sidey)

							// check bl and br
							if trees[i+sidex][j-sidey] == '#' && trees[i2+sidex][j2-sidey] == '#' {
								squares++

								fmt.Printf("square tl (%d, %d) tr (%d, %d) bl (%d, %d) br (%d, %d)\n", i, j, i2, j2, i+sidex, j+sidey, i2+sidex, j2+sidey)
							}
						}
					}
				}
			}
		}
	}

	println(squares)
}
