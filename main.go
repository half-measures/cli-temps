package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var temp int

func main() {
	//Idea, get a temp, convert to kelvin, C, and the other one, imperial?
	temp := input()
	fmt.Printf("The Temperature in (assuming) Fahrenheit is %d\n", temp)
	kelvintemp := getkelvin(temp)
	fmt.Printf("The Temperature in Kelvin is %dK\n", kelvintemp)
	ctemp := getcelsius(temp)
	fmt.Printf("The Temerature in disgusting Celsius is %dC\n", ctemp)
}

func input() int {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter the temp as a whole number:")
		fmt.Print(">> ")
		//Read input
		input, err := reader.ReadString('\n')
		if err != nil {
			//Handle severe read errors (rare in console interaction)
			fmt.Printf("Fatal error reading input: %v\n", err)
			continue
		}
		//trim it
		trimmedinput := strings.TrimSpace(input)

		//check min input

		if len(trimmedinput) == 0 {
			fmt.Println("Error, provide a value")
			continue
		}
		//convert to make sure its a int
		tempvalue, err := strconv.Atoi(trimmedinput)
		if err != nil {
			fmt.Println("Provide a number:", err)
			continue
		}
		return tempvalue //valid int, return it

	}
}

func getkelvin(kelvintemp int) int {

	tempinput := kelvintemp + 273 //Lazy formula
	return tempinput
}

func getcelsius(ctemp int) int {
	celtemp := ctemp * 5 / 9
	return celtemp
}
