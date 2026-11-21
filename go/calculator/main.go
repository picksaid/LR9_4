// Программа-фильтр: JSON с выборкой на stdin -> JSON с характеристиками на stdout.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const exitBadInput = 1

func main() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		fail("read stdin: %v", err)
	}
	var in Sample
	if err := json.Unmarshal(raw, &in); err != nil {
		fail("bad input: %v", err)
	}
	out, err := json.Marshal(describe(in.Numbers))
	if err != nil {
		fail("encode: %v", err)
	}
	fmt.Println(string(out))
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(exitBadInput)
}
