package main

import (
	"app/pqueue"
	"bufio"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {

	file, ferr := os.OpenFile("./input.txt", os.O_RDONLY, os.ModePerm)
	if ferr != nil {
		log.Fatal(ferr)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	hm := map[int]*pqueue.HeapItem[int]{}

	rm := map[*pqueue.HeapItem[int]]int{}
	pq := pqueue.New(func(a, b int) bool { return a > b })

	for {
		// line and number
		line, rerr := reader.ReadString('\n')
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			log.Fatal(rerr)
		}

		v, cerr := strconv.Atoi(strings.TrimSpace(line))
		if cerr != nil {
			log.Fatal(cerr)
		}

		// lookup
		item, has := hm[v]

		if has {
			*item.Value++
			pq.UpdateItem(item)
		} else {
			counter := 1
			new := &pqueue.HeapItem[int]{
				Value: &counter,
			}

			hm[v] = new
			rm[new] = v
			pq.PushItem(new)
		}
	}

	acc := 1

	for range 3 {
		item, err := pq.PopItem()
		if err != nil {
			break
		}

		println(rm[item], *item.Value)
		acc *= rm[item]
	}

	println(acc)
}
