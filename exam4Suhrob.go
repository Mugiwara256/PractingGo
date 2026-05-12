// // Task1
// package main
// import (
// 	"fmt"
// 	"unicode"
// )
// func normalizeName(name string)string{
// 	runesText:=[]rune(name)
// 	if runesText==nil{
// 		fmt.Println("Unknown")
// 	}
// 	unicode.ToUpper(runesText[0])
// 	return name
// }
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	normalizeName(text)
// 	fmt.Println(text)
// }

// // Task2
// package main
// import "fmt"

// func main(){
// 	human:=User{
// 		Name: "Suhrob",
// 		Age: 20,
// 	}
// 	updateUser(&human, "samir", 17)
// 	fmt.Println(isAdult(human))
// 	fmt.Println(human)
// }
// type User struct{
// 	Name string
// 	Age int
// }
// func updateUser(u *User, name string, age int){
// 	if u.Name!=""{
// 		u.Name=name
// 	}
// 	if u.Age>=0{
// 		u.Age=age
// 	}
// }
// func isAdult(u User)bool{
// 	if u.Age<18{
// 		return false
// 	}
// 	return true
// }


// // Task3
// package main
// import (
// 	"fmt"
// )
// type Account struct{
// 	Balance int
// }
// func Deposit(acc *Account, amount int){
// 	acc.Balance+=amount
// }
// func Withdraw(acc *Account, amount int)bool{
// 	if acc.Balance<=amount{
// 		return false
// 	}
// 	acc.Balance=acc.Balance-amount
// 	return true
// }
// func main(){
// 	money:=Account{
// 		Balance: 100,
// 	}
// 	Deposit(&money, 200)
// 	fmt.Println(Withdraw(&money, 101))
// }

// // Task4
// package main
// import "fmt"
// type User struct{
// 	Name string
// 	Age int
// }
// func main(){

// }
// func addUser(users []User, u User) []User{
// 	for _ , value:=range users{
// 		users = append(users, value)
// 	}
// }
// func updateUserByName(users []User, name string, newName string, newAge int){
// 	for i:=range users{
// 		user[i].Name == name{
			
// 		}
// 	}
// }