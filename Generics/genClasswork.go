// // Task1
// package main

// import "fmt"

// func Print[T any](value T){
// 	fmt.Println(value)
// }

// func main(){
// 	Print(10)
// 	Print("hello")
// 	Print(true)
// }

// // Task2
// package main

// import "fmt"

// func Min[T int | float64](a, b T)T{
// 	if a<b{
// 		return a
// 	}
// 	return b
// }

// func main(){
// 	fmt.Println(Min(3, 5))
// 	fmt.Println(Min(2.5, 1.1))
// }

// // Task3
// package main

// import "fmt"

// func SumSlice[T int | float64](nums []T) T{
// 	var sum T
// 	for _, value:=range nums{
// 		sum+=value
// 	}
// 	return T(sum)
// }
// func main(){
// 	fmt.Println(SumSlice([]int{1, 2, 3}))
// 	fmt.Println(SumSlice([]float64{1.5, 2.5}))
// }

// // Task4
// package main

// import "fmt"

// func Contains[T comparable](arr []T, value T)bool{
// 	for _, arrValue:=range arr{
// 		if arrValue==value{
// 			return true
// 		}
// 	}
// 	return false
// }

// func main(){
// 	fmt.Println(Contains([]int{1,2,3}, 2) )
// 	fmt.Println(Contains([]string{"a","b"}, "c"))
// }

// // Task5
// package main

// import "fmt"

// func Filter[T any](arr []T, fn func(T) bool) []T{
// 	var res []T
// 	for _, value:=range arr{
// 		if fn(value){
// 			res = append(res, value)
// 		}
// 	}
// 	return res
// }

// func main(){
// 	nums := []int{1,2,3,4,5}
// 	res:=Filter(nums, func(n int)bool{
// 		return n%2==0
// 	})
// 	fmt.Println(res)
// }