// package main
// import "fmt"
// func main(){
// 	for i:=1; i<=10; i++{
// 		fmt.Println(i*i)
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var a, b int
// 	sum:=0
// 	fmt.Scan(&a, &b)
// 	for i:=a; i<=b;i++{
// 		sum+=i
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main(){
// 	var n, z int
// 	fmt.Scan(&n)
// 	sum:=0
// 	for i:=1; i<=n ; i++{
// 		fmt.Scan(&z)
// 		if z>9 && z<100 && z%8==0{
// 			sum+=z
// 		}
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	var max int
// 	var cnt int
// 	for fmt.Scan(&n); n!=0; fmt.Scan(&n){
// 		if n>max {
// 			max=n
// 			cnt=1
// 		}else if n==max {
// 			cnt++
// 		}
// 	}
// 	fmt.Println(cnt)
// }

// package main
// import "fmt"
// func main() {
// 	var n, c, d int
// 	fmt.Scan(&n, &c, &d)
// 	for i := c; i <= n; i += c {
// 		if i%d != 0 {
// 			fmt.Print(i)
// 			break
// 		}
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	for {
// 		fmt.Scan(&n)
// 		if n<10{
// 			continue
// 		}
// 		if n>100{
// 			break
// 		}
// 		fmt.Println(n)
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var x, p, y int
// 	fmt.Scan(&x, &p, &y)
// 	years:=0
// 	for x<y{
// 		x = x + (x * p/100)
// 		years+=1
// 	}
// 	fmt.Println(years)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Print("Введите любое число: ")
// 	fmt.Scan(&n)
// 	for i:=n; i>=0; i--{
// 		fmt.Println(i)
// 	}
// 	fmt.Println("Поехали!")
// }

// package main
// import "fmt"
// func main(){
// 	const secretNumber = 7
// 	var userGuest int
// 	for {
// 		fmt.Print("Угадай число! : ")
// 		fmt.Scan(&userGuest)
// 		if userGuest!=secretNumber{
// 			fmt.Print("Не угадал, попробуй еще!  ")
// 		}else{
// 			fmt.Println("Ура! Ты угадал")
// 			return
// 		}
// 	}

// }

// package main
// import "fmt"
// func main(){
// 	const secretNumber = 16
// 	var userNumber int
// 	var cnt int = 1
// 	for userNumber!=secretNumber{
// 		fmt.Print("Угадай число!: ")
// 		fmt.Scan(&userNumber)
// 		if userNumber!=secretNumber{
// 			fmt.Println("Не угадал , попробуй еще: ")
// 			cnt++
// 		}
// 	}
// 	fmt.Println("Ура! Ты угадал за", cnt,"попыток")
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1; i<=10 ; i++{
// 		if i%2==0{
// 			continue
// 		}
// 		fmt.Println(i," ")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	totalSum:=0
// 	for {
// 		fmt.Print("Введите число (0 что бы прервать) : ")
// 		var n int
// 		fmt.Scan(&n)
// 		totalSum+=n
// 		if n==0{
// 			break
// 		}
// 	}
// 	fmt.Println(totalSum)
// }

// package main
// import "fmt"
// func main(){
// 	sum:=0
// 	var n int
// 	fmt.Scan(&n)
// 	for i:=1; i<=n;i++{
// 		if i%2==0{
// 			sum+=i
// 		}
// 	}
// 	fmt.Println(sum)
// }

// 7!=1*2*3*4*5*6*7=120*6*7=720*7=5040
// 4!=1*2*3*4=24

// package main
// import (
// 	"fmt"
// 	"math/big"
// )
// func main(){
// 	var input int64
// 	fmt.Print("Ввелите число факториала: ")
// 	fmt.Scan(&input)
// 	result:=big.NewInt(1)
// 	for i := int64(1); i <= input; i++ {
//         val := big.NewInt(i)
//         result.Mul(result, val)
//     }
//     fmt.Printf("%d! = %s\n", input, result.String())
// }

// package main
// import "fmt"
// func main(){
// 	var n uint64
// 	var square uint64 = 1
// 	fmt.Scan(&n)
// 	for i:=uint64(1); i<=n; i++{
// 		square=i*i
// 		fmt.Println(i,"*",i,"=",square)
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var h, w int
// 	fmt.Scan(&h, &w)
// 	for i:=0; i<h;i++{
// 		for j:=0 ; j<w ; j++{
// 			fmt.Print("*")
// 		}
// 		fmt.Println()
// 	}

// }

