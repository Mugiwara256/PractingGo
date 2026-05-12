// package main
// import "fmt"
// func main(){
// 	x:=10
// 	pointer:=&x
// 	fmt.Println(x)
// 	fmt.Println(pointer)
// 	fmt.Println(*pointer)
// }

// package main

// import (
// 	"fmt"
// )
// func main(){
// 	x:=5
// 	pointer:=&x
// 	*pointer=20
// 	fmt.Println(x)
// }

// package main
// import "fmt"
// func main(){
// 	x:=6
// 	double(&x)
// 	fmt.Println(x)
// }
// func double(a *int){
// 	*a=*a*2
// }

// package main
// import "fmt"
// func swap(a *int, b *int) {
// 	z := *a
// 	*a = *b
// 	*b = z
// }
// func main() {
// 	x := 5
// 	y := 10
// 	fmt.Println(x, y)
// 	swap(&x, &y)
// 	fmt.Println(x, y) 
// }

// package main
// import "fmt"
// func main() {
// 	nums := []int{1, 2, 3, 4, 5}

// 	for i := 0; i < len(nums); i++ {
// 		ptr := &nums[i]
// 		*ptr = *ptr + 10
// 	}

// 	fmt.Println(nums)
// }