package main
import (
	"errors"
	"fmt"
)

func main(){
	var printValue string = "Hello, World!"
	printMe(printValue)

	var numerator int = 10
	var denominator int = 1
	var result , remainder , err = intDivision(numerator, denominator)
	switch {
		case err != nil:
			fmt.Println(err)
		case remainder == 0:
			fmt.Println(result)
		default:
			fmt.Println(result, remainder)
	}
}

func printMe(printValue string){
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (int, int, error){
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder, errors.New("Error: Division by zero is not allowed.")
}