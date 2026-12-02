package main
import "fmt"

func main(){
	var myMap map[string]uint32 = make(map[string]uint32);
	fmt.Println(myMap)
	myMap["one"] = 1
	myMap["two"] = 2
	myMap["three"] = 3

	fmt.Println(myMap)
	fmt.Println(myMap["one"])
	fmt.Println(myMap["two"])
	fmt.Println(myMap["three"])

	var myMap2 = map[string]uint32{
		"one": 1,
		"two": 2,
		"three": 3,
	}
	fmt.Println(myMap2)
	fmt.Println(myMap2["one"])
	fmt.Println(myMap2["two"])
	fmt.Println(myMap2["three"])
	fmt.Println(myMap2["four"])

	var age , ok = myMap2["four"]
	if ok {
		fmt.Println("age:", age)
	}else{
		fmt.Println("age not found")
	}

	// for loop
	for key_name , value_name := range myMap2 {
		fmt.Printf("key_name: %v , value_list : %v \n", key_name, value_name)
	}

	// while loop
	var i int = 0
	for i < 10{
		fmt.Println("i:", i)
		i++
	}

}