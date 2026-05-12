// package main
// import "fmt"
// func main() {
//     var n int
//     fmt.Scan(&n)
//     if n > 0{
//         fmt.Println(1)
//     }else if n < 0{
//         fmt.Println(-1)
//     }else{
//         fmt.Println(0)
//     }
// }

// package main 
// import "fmt"
// func main(){
// 	var n int
// 	var sum int
// 	fmt.Scan(&n)
// 	for i:=1; i<=n; i++{
// 		sum+=i*i
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	var fact int = 1
// 	fmt.Scan(&n)
// 	for i:=1;i<=n;i++{
// 		fact*=i
// 	}
// 	fmt.Println(fact)
// }

// 

// package main 
// import "fmt"
// func main(){
// 	var a float64
// 	var n int
// 	fmt.Scan(&a, &n)
// 	sum:=1.0
// 	current:=1.0
// 	for i:=1 ; i<=n;i++{
// 		current*=a 
// 		sum+=current
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main() {
// 	var a, n float64
// 	fmt.Scan(&a, &n)
// 	res := 1.0
// 	if n > 0 {
// 		for i := 0; i < int(n); i++ {
// 			res *= a
// 		}
// 	} else if n < 0 {
// 		for i := 0; i < int(-n); i++ {
// 			res *= a
// 		}
// 		res = 1.0 / res
// 	}
// 	fmt.Println(res)
// }

