package main

import (
	"app/digits"
	"fmt"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type CommandOp int

const (
	CommandSet = iota
	CommandMul
	CommandDiv
	CommandSwap
	CommandOct
	CommandBksp
)

var CommandOpNames = map[CommandOp]string{
	CommandSet:  "CommandSet",
	CommandMul:  "CommandMul",
	CommandDiv:  "CommandDiv",
	CommandSwap: "CommandSwap",
	CommandOct:  "CommandOct",
	CommandBksp: "CommandBksp",
}

var CommandRegexes = map[CommandOp]*regexp.Regexp{
	CommandSet:  regexp.MustCompile(`^(\d+)$`),
	CommandMul:  regexp.MustCompile(`^\*(\d+)$`),
	CommandDiv:  regexp.MustCompile(`^\/(\d+)$`),
	CommandSwap: regexp.MustCompile(`^(\d+)\-\>(\d+)$`),
	CommandOct:  regexp.MustCompile(`^oct$`),
	CommandBksp: regexp.MustCompile(`^bksp$`),
}

type Command struct {
	op     CommandOp
	value1 int
	value2 int
}

func parseCommands(input string) []Command {
	inputString := input
	inputString = strings.ReplaceAll(inputString, "[", "")
	inputString = strings.ReplaceAll(inputString, "]", "")
	rawCommands := strings.Split(inputString, " ")
	commands := []Command{}

	for _, c := range rawCommands {
		for cmd, reg := range CommandRegexes {
			groups := reg.FindStringSubmatch(c)
			if len(groups) > 2 {
				v1, _ := strconv.Atoi(groups[1])
				v2, _ := strconv.Atoi(groups[2])
				commands = append(commands, Command{
					op:     cmd,
					value1: v1,
					value2: v2,
				})
				break
			} else if len(groups) > 1 {
				v1, _ := strconv.Atoi(groups[1])
				commands = append(commands, Command{
					op:     cmd,
					value1: v1,
				})
				break
			} else if len(groups) > 0 {
				commands = append(commands, Command{
					op: cmd,
				})
				break
			} else {
				// println("Ignoring command", c, reg.String(), groups)
			}
		}
	}

	return commands
}

// empty commands (1) + only a single cmd (9) + two commands (9 * 9) + plus all three cmd (9 * 9 * 9) = geometric combination ((9^4)-1)/(9-1) = 820
func generateCommutations(commands []Command) [][]Command {
	res := [][]Command{[]Command{}}

	for i := 0; i < len(commands); i++ {
		res = append(res, []Command{commands[i]})
		for j := 0; j < len(commands); j++ {
			res = append(res, []Command{commands[i], commands[j]})
			for k := 0; k < len(commands); k++ {
				res = append(res, []Command{commands[i], commands[j], commands[k]})
			}
		}
	}

	return res
}

func applyCommand(buffer []int, cmd Command) []int {
	switch cmd.op {
	case CommandSet:
		buffer = append(buffer, cmd.value1)
	case CommandMul:
		buffer = digits.IntToDigits(digits.DigitsToInt(buffer) * cmd.value1)
	case CommandDiv:
		buffer = digits.IntToDigits(digits.DigitsToInt(buffer) / cmd.value1)
	case CommandSwap:
		for i := 0; i < len(buffer); i++ {
			if buffer[i] == cmd.value1 {
				buffer[i] = cmd.value2
			}
		}
	case CommandBksp:
		if len(buffer) > 0 {
			buffer = buffer[:len(buffer)-1]
		}
	case CommandOct:
		val := digits.DigitsToInt(buffer)
		oct, _ := strconv.ParseInt(strconv.FormatInt(int64(val), 8), 10, 32)
		buffer = digits.IntToDigits(int(oct))
	default:
		log.Fatal("No command", cmd.op)
	}

	return buffer
}

func printComm(comm []Command) {
	for _, c := range comm {
		fmt.Printf("[")
		switch c.op {
		case CommandBksp:
			fmt.Printf("bksp")
		case CommandOct:
			fmt.Printf("oct")
		case CommandSet:
			fmt.Printf("%d", c.value1)
		case CommandMul:
			fmt.Printf("*%d", c.value1)
		case CommandDiv:
			fmt.Printf("/%d", c.value1)
		case CommandSwap:
			fmt.Printf("%d->%d", c.value1, c.value2)
		}
		fmt.Printf("] ")
	}
	fmt.Printf("\n")
}

func main() {
	file, ferr := os.ReadFile("./input.txt")
	if ferr != nil {
		log.Fatal(ferr)
	}

	cmds := parseCommands(string(file))

	comm := generateCommutations(cmds)

	reacheable := map[int][]Command{}
	for _, combination := range comm {
		// printComm(combination)

		res := []int{0} // we need the first zero!
		for _, cmd := range combination {
			res = applyCommand(res, cmd)
		}

		resVal := digits.DigitsToInt(res)
		_, e := reacheable[resVal]

		// if !e {
		// 	println("Duplicate for ", resVal)
		// 	print("  ")
		// 	printComm(reacheable[resVal])
		// 	print("  ")
		// 	printComm(combination)
		// }

		if !e || e && len(combination) < len(reacheable[resVal]) {
			reacheable[resVal] = combination
		}
	}

	results := slices.Collect(maps.Keys(reacheable))
	sort.Sort(sort.IntSlice(results))
	total := 0
	for _, n := range results {
		print(n, ": ")
		printComm(reacheable[n])
		total += n
	}

	// n = 9, r = 3, ((9^4)-1)/(9-1) = 820
	// println(len(comm)) // = 820 for the input, so correct permutations
	// println(len(reacheable)) // = 56 distinct result valuess

	// 9367 too low
	// 14845 because of the starting 0 fuckkkkkk
	println(total)
}
