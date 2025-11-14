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
	
func containsCommand(command,userInput string) bool{
	//TODO: i will make sure the command is the first word in the input
	return strings.HasPrefix(strings.TrimSpace(userInput),command+" ")
}
