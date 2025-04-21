package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/CryptiqCO/cadence-anchor/internal/cadence"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: cadsum <seed> <transcript-path>")
		os.Exit(1)
	}

	seed := os.Args[1]
	path := os.Args[2]

	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	ledger := cadence.NewLedger(seed)
	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ledger.Append(line)
		count++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Printf("entries=%d head=%s\n", count, ledger.HeadHex())
}

