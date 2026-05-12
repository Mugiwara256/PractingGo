// // Task1
// package main

// import (
// 	"errors"
// 	"fmt"
// 	"strings"
// )

// type Account struct{
// 	Login string
// 	Password string
// 	Active bool
// }
// var AccountData=make(map[string]Account)
// func Register(login, password string)error{
// 	login=strings.TrimSpace(login)
// 	if len(login)==0{
// 		err:=errors.New("Логин не может быть пустым")
// 		return err
// 	}
// 	password=strings.TrimSpace(password)
// 	if len(password)<5{
// 		err:=errors.New("Пароль должен быть больше 5")
// 		return err
// 	}
// 	_, exist:=AccountData[login]
// 	if exist==true{
// 		err:=errors.New("Такой логин уже существует")
// 		return err
// 	}
// 	AccountData[login]=Account{
// 		Login: login,
// 		Password: password,
// 		Active: true,
// 	}
// 	return nil
// }
// func Login(login, password string)(bool, error){
// 	login=strings.TrimSpace(login)
// 	if len(login)==0{
// 		err:=errors.New("Логин пустой")
// 		return false, err
// 	}
// 	acc, exist:=AccountData[login]
// 	if exist==false{
// 		err:=errors.New("Такой аккаунт уже существует")
// 		return false, err
// 	}
// 	if acc.Active==false{
// 		err:=errors.New("Аккаунт не активен")
// 		return false, err
// 	}
// 	if acc.Password!=password{
// 		err:=errors.New("Пароль не верный")
// 		return false, err
// 	}
// 	return true, nil
// }
// func Deactivate(login string){
// 	acc, exist:=AccountData[login]
// 	if exist==true{
// 		acc.Active=false
// 		AccountData[login]=acc
// 	}
// }
// func main(){
// 	Register("Suhrob", "12345")
// 	Register("Alijon", "qwerty")
// 	Register("Matlub", "11111")
// 	Register("Murod", "22222")
// 	Deactivate("Matlub")
// 	for _, value:=range AccountData{
// 		if value.Active==true{
// 			fmt.Printf("Активные аккаунты:%s\n", value.Login)
// 		}
// 	}
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	sales := []string{"phone", "laptop", "phone", "tablet", "phone", "laptop"}
// 	counts:=make(map[string]int)
// 	for _, value:=range sales{
// 		counts[value]++
// 	}
// 	fmt.Println("Статистика:")
// 	for product, count:=range counts{
// 		fmt.Printf("%s : %d\n", product, count)
// 	}
// 	fmt.Println("\nТовары проданные 1 раз:")
// 	for product, count:=range counts{
// 		if count==1{
// 			fmt.Println(product)
// 		}
// 	}
// 	var firstKey , secondKey string
// 	var firstMax , secondMax int
// 	for product, count:=range counts{
// 		if count>firstMax{
// 			secondMax=firstMax
// 			secondKey=firstKey

// 			firstMax=count
// 			firstKey=product
// 		}else if count>secondMax {
//             secondMax=count
// 			secondKey=product
//         }
// 	}
// 	fmt.Printf("Топ 1. %s (%d)\n", firstKey, firstMax)
//     fmt.Printf("Топ 2. %s (%d)\n", secondKey, secondMax)
// }

// // Task3
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type Student struct {
// 	Name string
// 	Grades []int
// }
// func average(grades []int) (float64, error) {
// 	if len(grades)==0 {
// 		return 0, errors.New("нет оценок")
// 	}
// 	sum:=0
// 	for _,g:=range grades {
// 		sum+=g
// 	}
// 	return float64(sum) / float64(len(grades)), nil
// }

// func main() {
// 	students := []Student{
// 		{Name: "Suhrob", Grades: []int{5, 4, 5, 5}},
// 		{Name: "Alijon", Grades: []int{3, 4, 3}},
// 		{Name: "Matlub", Grades: []int{4, 5, 4}},
// 		{Name: "Vali", Grades: []int{}},
// 	}

// 	var bestStudent Student
// 	var maxAvg float64
// 	var totalSumAvg float64
// 	var countValidStudents int

// 	for _,s:=range students {
// 		avg, err:= average(s.Grades)
// 		if err!=nil {
// 			fmt.Printf("Ошибка у %s: %v\n", s.Name, err)
// 			continue
// 		}

// 		totalSumAvg += avg
// 		countValidStudents++

// 		if avg > maxAvg {
// 			maxAvg = avg
// 			bestStudent=s
// 		}
// 	}

// 	if countValidStudents>0 {
// 		overallAvg:=totalSumAvg/float64(countValidStudents)
// 		fmt.Printf("\nЛучший студент: %s (%.2f)\n", bestStudent.Name, maxAvg)
// 		fmt.Printf("Общий средний балл: %.2f\n\n", overallAvg)

// 		fmt.Println("Студенты ниже среднего:")
// 		for _,s:=range students {
// 			avg,err:=average(s.Grades)
// 			if err==nil && avg<overallAvg {
// 				fmt.Printf("- %s: %.2f\n", s.Name, avg)
// 			}
// 		}
// 	}
// }

// // Task4
// package main
// import (
// 	"errors"
// 	"fmt"
// )
// type Transaction struct {
// 	ID     int
// 	Amount int
// 	Status string
// }
// func Sum(transactions []Transaction) (int, error) {
// 	sum := 0
// 	hasSuccess := false
// 	for _, t := range transactions {
// 		if t.Status == "success" {
// 			sum += t.Amount
// 			hasSuccess = true
// 		}
// 	}
// 	if !hasSuccess {
// 		return 0, errors.New("нет успешных транзакций")
// 	}
// 	return sum, nil
// }
// func main() {
// 	transactions := []Transaction{
// 		{ID: 1, Amount: 500, Status: "success"},
// 		{ID: 2, Amount: 1500, Status: "failed"},
// 		{ID: 3, Amount: 2000, Status: "success"},
// 		{ID: 4, Amount: 800, Status: "success"},
// 		{ID: 5, Amount: 3000, Status: "failed"},
// 	}
// 	filter := func(ts []Transaction, condition func(Transaction) bool) []Transaction {
// 		var result []Transaction
// 		for _, t := range ts {
// 			if condition(t) {
// 				result = append(result, t)
// 			}
// 		}
// 		return result
// 	}
// 	successOnly := filter(transactions, func(t Transaction) bool {
// 		return t.Status == "success"
// 	})
// 	largeOnly := filter(transactions, func(t Transaction) bool {
// 		return t.Amount > 1000
// 	})
// 	totalSum, err := Sum(transactions)
// 	fmt.Println("Успешные:", successOnly)
// 	fmt.Println("Больше 1000:", largeOnly)
// 	if err != nil {
// 		fmt.Println("Ошибка:", err)
// 	} else {
// 		fmt.Println("Общая сумма успешных:", totalSum)
// 	}
// }

