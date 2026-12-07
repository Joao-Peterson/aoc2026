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
	res := slices.Clone(buffer)
	switch cmd.op {
	case CommandSet:
		res = append(res, cmd.value1)
	case CommandMul:
		res = digits.IntToDigits(digits.DigitsToInt(res) * cmd.value1)
	case CommandDiv:
		res = digits.IntToDigits(digits.DigitsToInt(res) / cmd.value1)
	case CommandSwap:
		for i := 0; i < len(res); i++ {
			if res[i] == cmd.value1 {
				res[i] = cmd.value2
			}
		}
	case CommandBksp:
		if len(res) > 0 {
			res = res[:len(res)-1]
		}
	case CommandOct:
		val := digits.DigitsToInt(res)
		oct, _ := strconv.ParseInt(strconv.FormatInt(int64(val), 8), 10, 32)
		res = digits.IntToDigits(int(oct))
	default:
		log.Fatal("No command", cmd.op)
	}

	return res
}

func explore(buffer []int, currentSeq []Command, commands *[]Command, possible *map[int][]Command) {
	new := slices.Clone(buffer)
	// apply last cmd
	if len(currentSeq) > 0 {
		new = applyCommand(new, currentSeq[len(currentSeq)-1])

		// check max len
		if len(new) > 4 {
			return
		}
		// check redundant
		if slices.Compare(new, buffer) == 0 {
			return
		}
		// sanity check
		if len(currentSeq) > 10000 {
			// log.Fatal("Recursion is awesome, it's just that I suck")
			return
		}

	}

	val := digits.DigitsToInt(new)

	// if already seen, cut
	_, e := (*possible)[val]
	if e {
		return
	}

	// mark
	(*possible)[val] = currentSeq

	// recurse
	for _, c := range *commands {
		explore(
			new,
			append(currentSeq, c),
			commands,
			possible,
		)
	}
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
	possible := map[int][]Command{}

	explore([]int{0}, []Command{}, &cmds, &possible)

	results := slices.Collect(maps.Keys(possible))
	sort.Sort(sort.IntSlice(results))
	total := 0
	for _, n := range results {
		// println(n)
		// print(n, ": ")
		// printComm(possible[n])
		total += n
	}

	// example: 35332647
	// got:     30033162
	println(total)
}
