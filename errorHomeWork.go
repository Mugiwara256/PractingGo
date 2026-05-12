// // Task1
// package main

// import (
// 	"fmt"
// 	"strconv"
// )
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	text1, err:= strconv.Atoi(text)
// 	if err!=nil{
// 		fmt.Println("Ошибка", err)
// 		return
// 	}
// 	fmt.Printf("Число: %d", text1)
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	if n<0{
// 		fmt.Println("Ошибка : отрицательное число")
// 	}else{
// 		fmt.Println(n*n)
// 	}
// }

// // Task3
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	chek:=checkEven(n)
// 	fmt.Println(chek)
// }
// func checkEven(n int) error{
// 	err:=errors.New("Ошибка : число нечетное")
// 	if n%2==0{
// 		return  nil
// 	}
// 	return err
// }

// // Task4
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func main(){
// 	var a, b int
// 	fmt.Scan(&a, &b)
// 	res, err:=divide(a, b)
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(res)
// 	}
// }
// func divide(a, b int)(int , error){
// 	if b==0{
// 		err:=errors.New("Ошибка : деления на ноль")
// 		return 0, err
// 	}
// 	return a/b, nil
// }

// // Task5
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func find (arr []int, target int)(int, error){
// 	err:=errors.New("Ошибка : элемент не найден")
// 	for i:=0; i<len(arr); i++{
// 		if arr[i]==target{
// 			return i, nil
// 		}
// 	}
// 	return 0 , err
// }
// func main(){
// 	slice:=[]int{}
// 	var n int
// 	fmt.Println("Вводите размер слайса:")
// 	fmt.Scan(&n)
// 	for i:=0 ; i<n; i++{
// 		var value int
// 		fmt.Scan(&value)
// 		slice=append(slice, value)
// 	}
// 	var target int
// 	fmt.Println("Введите таргет:")
// 	fmt.Scan(&target)
// 	fmt.Println(find(slice, target))
// }

// // Task6
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func validateName(name string) error{
// 	err:=errors.New("Ошибка: слишком короткое имя")
// 	if len(name)<3 || name==""{
// 		return err
// 	}
// 	return nil
// }
// func main(){
// 	var name string
// 	fmt.Scan(&name)
// 	res:=validateName(name)
// 	fmt.Println(res)

// }

// // Task7
// package main

// import (
// 	"bufio"
// 	"errors"
// 	"fmt"
// 	"os"
// 	"strings"
// )
// func register(age int, name string) error {
// 	if age < 18 {
// 		return errors.New("доступ запрещён")
// 	}
// 	if strings.TrimSpace(name) == "" {
// 		return errors.New("имя обязательно")
// 	}
// 	return nil
// }

// func main() {
// 	var age int
// 	scanner := bufio.NewScanner(os.Stdin)
// 	fmt.Scan(&age)
// 	scanner.Scan() 
// 	name := scanner.Text()
// 	name = strings.TrimSpace(name)

// 	err := register(age, name)
// 	if err != nil {
// 		fmt.Printf("Ошибка: %v\n", err)
// 	}
// }

// // Task8
// package main

// import (
// 	"errors"
// 	"fmt"
// 	"strconv"
// )

// func validate(input string) error {
// 	num, err := strconv.Atoi(input)
// 	if err != nil {
// 		return errors.New("некорректный ввод")
// 	}
// 	if num <= 0 {
// 		return errors.New("число должно быть положительным")
// 	}
// 	if num%2 != 0 {
// 		return errors.New("число должно быть чётным")
// 	}
// 	return nil
// }

// func main() {
// 	var input string
// 	fmt.Scan(&input)

// 	err := validate(input)
// 	if err != nil {
// 		fmt.Printf("Ошибка: %v\n", err)
// 	} else {
// 		fmt.Println("OK")
// 	}
// }

// // Task9
// package main

// import (
// 	"errors"
// 	"fmt"
// )

// func sumPositive(arr []int) (int, error) {
// 	sum := 0
// 	for _, v := range arr {
// 		if v < 0 {
// 			return 0, errors.New("найдено отрицательное число")
// 		}
// 		sum += v
// 	}
// 	return sum, nil
// }

// func main() {
// 	var n int
// 	fmt.Scan(&n)

// 	nums := make([]int, n)
// 	for i := 0; i < n; i++ {
// 		fmt.Scan(&nums[i])
// 	}

// 	res, err := sumPositive(nums)
// 	if err != nil {
// 		fmt.Printf("Ошибка: %v\n", err)
// 	} else {
// 		fmt.Println(res)
// 	}
// }

