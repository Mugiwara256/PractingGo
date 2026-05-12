// // Task1
// package main

// import "fmt"

// func main(){
// 	af:=func(){
// 		fmt.Println("Привет, Go")
// 	}
// 	af()
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	result:=func(a, b int)int{
// 		return a+b
// 	}
// 	fmt.Println(result(4,9))
// }

// // Task3
// package main

// import "fmt"
// func main(){
// 	check:=func(a int)bool{
// 		if a%2==0{
// 			return true
// 		}
// 		return false
// 	}
// 	fmt.Println(check(4))
// 	fmt.Println(check(7))
// }

// // Task4
// package main

// import "fmt"
// func main(){
// 		nums:=[]int{1,2,3,4,5}
// 		multipledTwo:= func(num []int)[]int{
// 			for i, value:= range num{
// 				num[i]=value*2
// 			}
// 			return num
// 		}
// 		fmt.Println(multipledTwo(nums))
// 	}

// // Task5
// package main

// import "fmt"
// func main(){
// 	nums:=[]int{1, 2, 3, 4, 5}
// 	maxVal:=func(num []int)int{
// 		maxx:=num[0]
// 		for _, value:=range num{
// 				if value>maxx{
// 						maxx=value
// 					}
// 			}
// 			return maxx
// 		}
// 		fmt.Println(maxVal(nums))
// 	}

// // Task6
// package main

// import "fmt"
// func main(){
// 	count:=0
// 	plus:=func()int{
// 		count++
// 		return count
// 	}
// 	fmt.Println(plus())
// 	fmt.Println(plus())
// 	fmt.Println(plus())
// }

// package main

// import "fmt"
// func main(){
// 	nums:=[]int{1, 2, 3, 4, 5 , 6}
// 	chetChis:=func(num []int)[]int{
// 		var result []int
// 		for _, value:=range num{
// 			if value%2==0{
// 				result = append(result, value)
// 			}
// 		}
// 		return result
// 	}
// 	fmt.Println(chetChis(nums))
// }

