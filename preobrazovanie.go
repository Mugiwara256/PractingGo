// // Task1

// package main

// import (
// 	"fmt"
// 	"strconv"
// )
// func main(){
// 	var num string
// 	fmt.Scan(&num)
// 	n, err:=strconv.Atoi(num)
// 	if err!=nil{
// 		fmt.Println("ошибка:неправильный ввод")
// 		return
// 	}
// 	if n<0{
// 		fmt.Println("отрицательное число")
// 	}else{
// 		fmt.Println(n*n)
// 	}
// }

// // Task2

// package main

// import "fmt"
// func main(){
// 	var num float64
// 	fmt.Scan(&num)
// 	i:=int(num)
// 	res:=num-float64(i)
// 	fmt.Printf("Целое:%d , Разница:%.1f", i, res)
// }

// // Task3
// package main

// import "fmt"
// func main(){
// 	var c string
// 	fmt.Scan(&c)
// 	char:=c[0]
// 	fmt.Printf("%d %c", char, char+1)
// }

// // Task4
// package main

// import (
// 	"fmt"
// 	"unicode"
// )
// func main(){
// 	var s string
// 	fmt.Scan(&s)
// 	runes:=[]rune(s)
// 	for i, value:=range runes{
// 		low:=unicode.ToLower(value)
// 		if low=='a' || low=='e' || low=='i' || low=='o' || low=='u' || low=='y'{
// 			runes[i]='*'
// 		}
// 	}
// 	fmt.Println(string(runes))
// }

// // Task5
// package main

// import (
// 	"fmt"
// 	"unicode"
// )
// func main(){
// 	var n string
// 	fmt.Scan(&n)
// 	runes:=[]rune(n)
// 	for _, value:=range runes{
// 		if unicode.IsDigit(value)==false{
// 			fmt.Println("не число")
// 			return
// 		}
// 	}
// 	fmt.Println("Число")
// }

// // Task6
// package main

// import (
// 	"fmt"
// 	"strconv"
// )
// func main(){
// 	var n string
// 	fmt.Scan(&n)
// 	runes:=[]rune(n)
// 	revRunes:=make([]rune,len(runes))
// 	for i:=0; i<len(runes); i++{
// 		revRunes[i]=runes[len(runes)-1-i]
// 	}
// 	res, _:=strconv.Atoi(string(revRunes))
// 	fmt.Println(res)
// }

// // Task7
// package main

// import (
// 	"fmt"
// 	"strconv"
// )
// func main(){
// 	var num string
// 	fmt.Scan(&num)
// 	runes:=[]rune(num)
// 	sum:=0
// 	for _, value:=range runes{
// 		n, _:=strconv.Atoi(string(value))
// 		sum+=n
// 	}
// 	fmt.Println(sum)
// }

// // Task8
// package main

// import (
// 	"fmt"
// 	"unicode"
// )
// func main(){
// 	var num string
// 	fmt.Scan(&num)
// 	runes:=[]rune(num)
// 	sumD:=0
// 	sumS:=0
// 	for _, value:=range runes{
// 		if unicode.IsDigit(value)==true{
// 			sumD++
// 		}else if unicode.IsLetter(value)==true{
// 			sumS++
// 		}
// 	}
// 	fmt.Printf("Буквы: %d, Цифры:%d", sumS, sumD)
// }

