// // Task1
// package main

// import "fmt"
// func main(){
// 	slice:=[]string{"go", "java", "go", "python", "java", "rust" }
// 	uniq:=make(map[string]bool)
// 	for _, value:=range slice{
// 		uniq[value]=true
// 	}
// 	fmt.Println(len(uniq))
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	slice:=[]int{4, 7, 1, 9, 7, 2, 1}
// 	mmm:=make(map[int]bool)
// 	for _, value:=range slice{
// 		if mmm[value]==true{
// 			fmt.Println(value)
// 			return
// 		}
// 		mmm[value]=true
// 	}
// 	fmt.Println("нет воторов")

// }

// // Task3
// package main

// import "fmt"
// func main(){
// 	slice:=[]string{"go", "cat", "dog", "hi", "code", "sun"}
// 	mmm:=make(map[int][]string)
// 	for _, value:=range slice{
// 		lenth:=len(value)
// 		mmm[lenth]=append(mmm[lenth], value)
// 	}
// 	fmt.Println(mmm)
// }

// // Task4
// package main

// import "fmt"
// func main(){
// 	mmm:=make(map[rune]int)
// 	str:="banana"
// 	for _, value:=range str{
// 		mmm[value]++
// 	}
// 	for char, count:=range mmm{
// 		fmt.Printf("%c:%d\n", char, count)
// 	}
// }

// // Task5
// package main

// import (
// 	"fmt"
// )
// func main(){
// 	a:=[]int{1, 2, 3, 4, 5, 2}
// 	b:=[]int{3, 5, 7, 3, 1}
// 	chek:=make(map[int]bool)
// 	for _, value:=range a{
// 		chek[value]=true
// 	}
// 	res:=make(map[int]bool)
// 	for _, value:=range b{
// 		if chek[value]==true{
// 			res[value]=true
// 		}
// 	}
// 	var result []int
// 	for num := range res{
// 		result = append(result, num)
// 	}
// 	fmt.Println(result)
// }

