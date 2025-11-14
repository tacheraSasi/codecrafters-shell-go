package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
type builtin int

const (
	echo builtin = iota
	help
	exit
	type_
)

func (b builtin) String() string {
	return [...]string{"echo", "help", "exit", "type"}[b]
}
var builtins = map[string]bool{
	echo.String():  true,
	exit.String():  true,
	help.String(): true,
	type_.String(): true,
}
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
		
		if containsCommand("echo",command) {
			fmt.Println(strings.TrimSpace(command[len("echo "):]))
			continue
		}
		
		if containsCommand("help",command){
			fmt.Println("Available commands:")
			fmt.Println("exit - Exit the shell")
			fmt.Println("help - Display this help message")
			continue
		}
		
		println(command[:len(command)-1] + ": command not found")}
}

func HandlerType(command string) builtin {
	switch command {
	case "echo":
		return echo
	case "help":
		return help
	case "exit":
		return exit
	case "type":
		return type_
	default:
		return -1
	}
}
	
func containsCommand(command,userInput string) bool{
	return strings.HasPrefix(strings.TrimSpace(userInput),command+" ")
}
