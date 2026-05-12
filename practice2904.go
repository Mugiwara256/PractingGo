// // Task1
// package main

// import (
// 	"fmt"
// 	"strings"
// 	"unicode"
// )

// type User struct{
// 	Login string
// 	Password string
// }
// var mapSlice=make(map[string]User)
// func Login(login, password string)bool{
// 	noSpacelog:=strings.TrimSpace(login)
// 	if len(noSpacelog)==0{
// 		return false
// 	}
// 	user,exist:=mapSlice[noSpacelog]
// 	if exist==false{
// 		return false
// 	}
// 	if user.Password!=password{
// 		return false
// 	}
// 	if len(password)<6{
// 		return false
// 	}
// 	hasDigit:=false
// 	hasLater:=false
// 	runes:=[]rune(password)
// 	for _, value:=range runes{
// 		if unicode.IsDigit(value)==true{
// 			hasDigit=true
// 		}
// 		if unicode.IsLetter(value)==true{
// 			hasLater=true
// 		}
// 	}
// 	return hasDigit && hasLater
// }

// func main(){
// 	user:=User{
// 		Login: "Sjkloooo",
// 		Password: "etyu78i",
// 	}
// 	fmt.Println(Login(user.Login, user.Password))
// }

// // Исправленный вариант
// package main

// import (
// 	"fmt"
// 	"strings"
// 	"unicode"
// )
// type User struct{
// 	Login string
// 	Password string
// }
// var mapSlice=make(map[string]User)
// func Registr(login, password string)bool{
// 	noSpacelog:=strings.TrimSpace(login)
// 	if len(noSpacelog)==0{
// 		return false
// 	}
// 	_, exist:=mapSlice[noSpacelog]
// 	if exist==true{
// 		return false
// 	}
// 	if len(password)<6{
// 		return false
// 	}
// 	hasDigit:=false
// 	hasLater:=false
// 	runes:=[]rune(password)
// 	for _, value:=range runes{
// 		if unicode.IsDigit(value)==true{
// 			hasDigit=true
// 		}
// 		if unicode.IsLetter(value)==true{
// 			hasLater=true
// 		}

// 	}
// 	if hasDigit==true && hasLater==true {
// 		mapSlice[noSpacelog] = User{Login: noSpacelog, Password: password}
// 		return true
// 		}
// 		return false
// 	}

// 	func Login(login, password string) bool {
// 	noSpacelog := strings.TrimSpace(login)
// 	user, exist := mapSlice[noSpacelog]
// 	if !exist {
// 		return false
// 	}
// 	return user.Password == password
// }

// func main(){
// 	fmt.Println(Registr("Suhrob", "Suhrob1234"))
// 	fmt.Println(Login("Suhrob", "Suhrob1234"))
// 	fmt.Println(Registr("Ali", "qwerty1"))
// }

// // Task2
// package main

// import "fmt"
// func main(){
// 	votes := []string{"Ali", "Umed", "Ali", "Azam", "Ali", "Umed"}
// 	count:=make(map[string]int)
// 	for _, value:=range votes{
// 		count[value]++
// 	}
// 	winner:=""
// 	maxVotes:=0
// 	for value, count:=range count{
// 		if count>maxVotes{
// 			maxVotes=count
// 			winner=value
// 		}
// 	}
// 	fmt.Println(winner)
// }

// // Task3
// package main

// import "fmt"
// type Employee struct{
// 	Name string
// 	Salary int
// }
// func main(){
// employes:=[]Employee{
// 	{Name:"Suhrob", Salary: 3000},
// 	{Name:"Alijon", Salary: 2000},
// 	{Name:"Matlub", Salary: 500},
// 	{Name:"Vali", Salary: 1500},
// 	{Name:"Kabil", Salary: 2000},
// }
// 	if len(employes)==0{
// 		fmt.Println("Список работников пуст")
// 		return
// 	}
// 	maxSalary:=employes[0]
// 	totalSal:=0

// 	for _, value:=range employes{
// 		if value.Salary>maxSalary.Salary{
// 			maxSalary=value
// 		}
// 		totalSal+=value.Salary
// 	}
// 	average:=totalSal/len(employes)
// 	fmt.Printf("Самая высокая зарплата у %s : %d\n", maxSalary.Name, maxSalary.Salary)
// 	for _, value:=range employes{
// 		if value.Salary>average{
// 			fmt.Printf("Cотрудник с зарплатой больше среднего:%s : %d\n", value.Name, value.Salary)
// 		}
// 	}
// }

// // Task4

// package main

// import "fmt"
// type Client struct{
// 	Name string
// 	Money int
// }
// func main(){
// 	clients:=[]Client{
// 		{Name:"Suhrob", Money: 3000},
// 		{Name:"Alijon", Money: 2000},
// 		{Name:"Matlub", Money: 500},
// 		{Name:"Vali", Money: 1500},
// 		{Name:"Kabil", Money: 2000},
// 		{Name: "Murod", Money: 1999},
// 		{Name: "Abdulloh", Money: 900},
// 	}
// 	More1000Money:=func(c []Client){
// 		fmt.Println("Клиенты с суммой больше 1000:")
// 		for _, value:=range clients{
// 			if value.Money>1000{
// 				fmt.Printf("%s : %d\n", value.Name, value.Money)
// 			}
// 		}
// 	}
// 	letterA:=func(c []Client){
// 		fmt.Println("Клиенты у которых имя начинается на A:")
// 		for _, value:=range clients{
// 			if value.Name[0]=='A'{
// 				fmt.Printf("%s\n", value.Name)
// 			}
// 		}
// 	}
// 	totalSum:=func(c []Client)int{
// 		sum:=0
// 		for _, value:=range clients{
// 			sum+=value.Money
// 		}
// 		return sum
// 	}
// 	More1000Money(clients)
// 	letterA(clients)
// 	fmt.Printf("Общая сумма клиентов: %d", totalSum(clients))

// }

// // Task5

// package main

// import "fmt"

// type Customer struct {
// 	ID   int
// 	Name string
// 	City string
// }
// func main() {
// 	crm := make(map[int]Customer)
// 	crm[1] = Customer{ID: 1, Name: "Suhrob", City: "Dushanbe"}
// 	crm[2] = Customer{ID: 2, Name: "Ali", City: "Khujand"}
// 	crm[3] = Customer{ID: 3, Name: "Umed", City: "Dushanbe"}
// 	idToFind := 1
// 	if customer, ok := crm[idToFind]; ok {
// 		fmt.Printf("Found: %s from %s\n", customer.Name, customer.City)
// 	}
// 	if temp, ok := crm[1]; ok {
// 		temp.City = "Dushanbe (Updated)"
// 		crm[1] = temp
// 	}
// 	delete(crm, 2)
// 	fmt.Println("Customers in Dushanbe:")
// 	for _, c := range crm {
// 		if c.City == "Dushanbe" || c.City == "Dushanbe (Updated)" {
// 			fmt.Printf("ID: %d, Name: %s\n", c.ID, c.Name)
// 		}
// 	}
// }

