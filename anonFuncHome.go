// // Task1
// package main

// import (
// 	"fmt"
// 	"unicode"
// )
// func main(){
// 	var password string
// 	fmt.Scan(&password)
// 	check:=func(pass string)bool{
// 		if len(pass)<6{
// 			return false
// 		}
// 		hasD:=false
// 		hasLat:=false
// 		for _, value:=range pass{
// 			if unicode.IsDigit(value)==true{
// 				hasD=true
// 			}
// 			if unicode.IsLetter(value)==true{
// 				hasLat=true
// 			}
// 		}
// 		return hasD && hasLat
// 	}
// 	fmt.Println(check(password))
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	words:= []string{"go", "backend", "api", "database", "sql"}
// 	count:=func( nums []string, n int)int{
// 		cnt:=0
// 		for _, value:=range nums{
// 			if len(value)>n{
// 				cnt++
// 			}
// 		}
// 		return cnt
// 	}
// 	n:=3
// 	fmt.Println(count(words,n))
// }

// // Task3
// package main

// import "fmt"
// func main(){
// 	nums:=[]int{4, -2, 7, -9, 0, 3}
// 	deleteMinus:=func(num []int)[]int{
// 		var resSlice []int
// 		for _, value:=range num{
// 			if value>=0{
// 				resSlice = append(resSlice, value)
// 			}
// 		}
// 		return resSlice
// 	}
// 	fmt.Println(deleteMinus(nums))
// }

// // Task4
// package main

// import (
// 	"fmt"
// 	"strings"
// 	"unicode"
// )
// func main(){
// 	names := []string{"ali", "UMED", " rustam ", "SaId"}
// 	delSpace:=func(slice []string)[]string{
// 		var res []string
// 		for _, value:=range slice{
// 			noSpace:=strings.TrimSpace(value)
// 			noBig:=strings.ToLower(noSpace)
// 			firstBig:=[]rune(noBig)
// 			firstBig[0]=unicode.ToUpper(firstBig[0])
// 			res = append(res, string(firstBig))
// 		}
// 		return res
// 	}
// 	fmt.Println(names)
// 	fmt.Println(delSpace(names))
// }

// // Task5
// package main

// import (
// 	"fmt"
// 	"strconv"
// 	"unicode"
// )
// func main(){
// 	s:="a1b22c3"
// 	numFunc:=func(s string)int{
// 		runes:=[]rune(s)
// 		sum:=0
// 		for _, value:=range runes{
// 			if unicode.IsDigit(value)==true{
// 				digit, _:=strconv.Atoi(string(value))
// 				sum+=digit
// 			}
// 		}
// 		return sum
// 	}
// 	fmt.Println(numFunc(s))
// }

// // Task6
// package main

// import "fmt"
// func main(){
// 	s:="aabbcdd"
// 	uniqFunc:=func(s string)string{
// 		count:=make(map[rune]int)
// 		for _, value:=range s{
// 			count[value]++
// 		}
// 		for _, value:=range s{
// 			if count[value]==1{
// 				return string(value)
// 			}
// 		}
// 		return "нету"
// 	}
// 	fmt.Println(uniqFunc(s))
// }

// // Task7
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func main(){
// 	add:=func(a, b float64)float64{
// 		return a+b
// 	}
// 	sub:=func(a, b float64)float64{
// 		return a-b
// 	}
// 	mul:=func(a, b float64)float64{
// 		return a*b
// 	}
// 	div:=func(a, b float64)(float64, error){
// 		if a==0 || b==0{
// 			return 0,errors.New("Ошибка: деление на ноль")
// 		}
// 		return a/b, nil
// 	}
// 	a:=10.0
// 	b:=0.0
// 	fmt.Println(add(a, b))
// 	fmt.Println(sub(a, b))
// 	fmt.Println(mul(a, b))
// 	fmt.Println(div(a, b))
// }

// // Task8
// package main

// import "fmt"
// type Order struct{
// 	Id int
// 	Amount int
// 	Status string
// }
// func main(){
// 	orders := []Order{ {1, 500, "new"},
// 		{2, 1200, "paid"},
// 		{3, 300, "paid"},
// 		{4, 900, "failed"},
// 		}
// 	AllSum:=func(o []Order)int{
// 		sum:=0
// 		for _, value:=range	o{
// 			if value.Status=="paid"{
// 				sum+=value.Amount
// 			}
// 		}
// 		return sum
// 	}
// 	fmt.Println(AllSum(orders))
// }

// // Task9
// package main

// import "fmt"
// func main(){
// 	id:=0
// 	nextID:=func()int{
// 		id++
// 		return id
// 	}
// 	fmt.Println(nextID())
// 	fmt.Println(nextID())
// 	fmt.Println(nextID())
// }

// // Task10
// package main

// import (
// 	"fmt"
// )
// type User struct{
// 	Name string
// 	Age int
// }
// func main(){
// 	users := []User{ 
// 			{"Ali", 17},
// 			{"Umed", 20},
// 			{"Rustam", 15},
// 			{"Said", 22}, 
// 		}
// 	AdultFunc:=func(u []User)[]User{
// 		var slice []User
// 		for _, value:=range u{
// 			if value.Age>=18{
// 				slice=append(slice, value)
// 			}
// 		}
// 		return slice
// 	}
// 	fmt.Println(AdultFunc(users))
// }
