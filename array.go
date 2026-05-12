// package main
// import "fmt"
// func main(){
// 	mySlice:=[]int{5,10,15}
// 	var numb int
// 	fmt.Scan(&numb)
// 	mySlice=append(mySlice, numb)
// 	for _, value:=range mySlice{
// 		fmt.Print(value," ")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var a,b,c,d,e int
// 	fmt.Scan(&a, &b, &c, &d, &e)
// 	mySlice:=[]int{a, b, c, d, e}
// 	max:=mySlice[0]
// 	for _ , value:=range mySlice{
// 		if value > max {
// 			max=value
// 		}
// 	}
// 	fmt.Print(max)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	nums := []int{}
// 	for i:=0;i<n;i++{
// 		var temp int
// 		fmt.Scan(&temp)
// 		nums=append(nums,temp)
// 	}
// 	sum:=0
// 	for _ , value:=range nums{
// 		sum+=value
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main() {
// 	var a, b int
// 	fmt.Scan(&a, &b)
// 	for i := b; i >= a; i-- {
// 		if i % 7 == 0 {
// 			fmt.Println(i)
// 			return
// 		}
// 	}
// 	fmt.Println("NO")
// }

// package main
// import "fmt"
// func main() {
//     var n int
//     fmt.Scan(&n)
//     if n >= 11 && n <= 14 {
//         fmt.Printf("%d korov\n", n)
//     } else {
//         lastDigit := n % 10

//         if lastDigit == 1 {
//             fmt.Printf("%d korova\n", n)
//         } else if lastDigit >= 2 && lastDigit <= 4 {
//             fmt.Printf("%d korovy\n", n)
//         } else {
//             fmt.Printf("%d korov\n", n)
//         }
//     }
// }

// package main
// import "fmt"
// func main() {
//     var n int
//     fmt.Scan(&n)
//     res := 1
//     for res <= n {
//         fmt.Print(res, " ")
//         res = res * 2
//     }
// }

