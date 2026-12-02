package main
import "fmt"

func main(){

	// slice
	var intSlice []int32 = []int32{1, 2, 3}
	fmt.Println(intSlice)
	fmt.Println("len:", len(intSlice),cap(intSlice))
	intSlice = append(intSlice, 4)
	fmt.Println(intSlice)
	fmt.Println("len:", len(intSlice),cap(intSlice))

	var intSlice2 []int32 = []int32{5, 6, 7}
	intSlice = append(intSlice , intSlice2...)
	fmt.Println(intSlice)
	
	var intSlice3 []int32 = make([]int32, 5, 7)

	fmt.Println(intSlice3)
	intSlice3 = append(intSlice3, 4)
	fmt.Println(intSlice3)
	
	
	








	// array
	// var intArr [3]int = [3]int{0, 0, 0}
	var intArr [3]int = [...]int{1, 2, 3}

	intArr[0] = 4
	fmt.Println("TTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTT" ,intArr)
	fmt.Println("len:", len(intArr))
	fmt.Println(intArr[1:3])
	fmt.Println(intArr[0])


	fmt.Println(&intArr[0])
	fmt.Println(&intArr[1])
	fmt.Println(&intArr[2])


}