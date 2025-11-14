package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command,err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		
		if strings.TrimSpace(command) == "exit 0"{
			os.Exit(0)
		}
		println(command[:len(command)-1] + ": command not found")}
	}
