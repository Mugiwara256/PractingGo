// // Task1
// package main

// import "fmt"
// func main(){
// 	numbers:=[]int{1,2,2,3,1,1}
// 	numbersMap:=make(map[int]int)
// 	for _, num:=range numbers{
// 		numbersMap[num]++
// 	}
// 	fmt.Println(numbersMap)
// }

// // Task2
// package main
// import "fmt"
// func main(){
// 	mmm:=map[string]int{
// 		"banana":10,
// 		"milk":20,
// 		// "apple":40,
// 	}
// 	for k, value:=range mmm{
// 		if k=="apple"{
// 			fmt.Println(value)
// 			return
// 		}
// 	}
// 	fmt.Println("нету такого продукта")
// }

// // Task3
// package main

// import "fmt"
// func main(){
// 	mmm:=map[string]int{
// 		"Ali":20,
// 		"Umed":23,
// 		"Vali":19,
// 	}
// 	delete(mmm, "Vali")
// 	fmt.Println(mmm)
// }

// // Task4
// package main

// import "fmt"
// func main(){
// 	mmm:=map[string]int{
// 		"Ali":80,
// 		"Umed":95,
// 		"Vali":78,
// 	}
// 	maxVal:=0
// 	for _, value:=range mmm{
// 		if value>maxVal{
// 			maxVal=value
// 		}
// 	}
// 	fmt.Println(maxVal)
// }

// // Task5
// package main

// import "fmt"
// func main(){
// 	slice:=[]string{"go", "golang", "code"}
// 	mmmLen:=make(map[string]int)
// 	for _, value:= range slice{
// 		mmmLen[value]=len(value)
// 	}
// 	fmt.Println(mmmLen)
// }

// // Task Bonus
// package main

// import "fmt"

// func main() {
// 	slice := []string{"go", "golang", "code", "go", "code", "go"}
// 	res := make(map[string]map[string]int)

// 	for _, word := range slice {
// 		if res[word] == nil {
// 			res[word] = make(map[string]int)
// 			res[word]["len"] = len(word)
// 		}
// 		res[word]["count"]++
// 	}

// 	fmt.Println(res)
// }