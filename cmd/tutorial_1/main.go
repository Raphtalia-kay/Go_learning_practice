package main
import "fmt"

func main(){
	// fmt.Println("Hello, World!")
	var intNum int = 32769
	intNum = intNum + 1
	fmt.Println(intNum)

	var floatNum float64 = 12345678.9
	fmt.Println(floatNum)

	var floatNum32 float32 = 10.1
	var intNum32 int32 = 10
	var result float64 = float64(floatNum32) + float64(intNum32)
	fmt.Println(result)

	var intNum1 int = 3
	var intNum2 int = 4
	var result1 int = intNum1 % intNum2
	fmt.Println(result1)

	var myString string = "Hello, World!"
	fmt.Println(myString)
	fmt.Println(len(myString))

	var myChar rune = 'A'
	fmt.Println(myChar)
	fmt.Println(string(myChar))

	var myBool bool = true;
	fmt.Println(myBool)

	var unsignedInt int32
	fmt.Println(unsignedInt)

	var b rune = '🤣'
	fmt.Println(b)

	var name = "John Doe"
	fmt.Println(name)
	
	new_name := "Jane Doe"
	fmt.Println(new_name)

}