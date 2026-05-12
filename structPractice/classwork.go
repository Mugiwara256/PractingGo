// // Task1
// package main

// import "fmt"

// type User struct{
// 	Name string
// 	Age int
// }
// func printUser(u User){
// 	fmt.Printf("Name:%s,Age:%d",u.Name, u.Age)
// }

// func main(){
// 	u:= User{
// 		Name:"Ali",
// 		Age:20,
// 	}
// 	printUser(u)
// }


// // Task2
// package main
// import "fmt"
// type User struct{
// 	Name string
// 	Age int
// }

// func main(){
// 	u:= User{
// 		Name:"Ali",
// 		Age:20,
// 	}
// 	increaseAge(&u)
// }

// func increaseAge(u *User){
// 	fmt.Printf("Age = %d,",u.Age+1)
// }


// // Task3
// package main
// import "fmt"
// type User struct{
// 	Name string
// 	Age int
// }
// func printUser(u User){
// 	fmt.Printf("Name:%s,Age:%d\n",u.Name, u.Age)
// }
// func (u *User) rename(newName string){
// 	fmt.Scan(&newName)
// 	u.Name=newName
// }
// func main(){
// 	u:= User{
// 		Name:"Ali",
// 		Age:20,
// 	}
// 	printUser(u)
// 	fmt.Println("Введите новое имя:")
// 	u.rename(u.Name)
// 	printUser(u)
// }

// //Task4
// package main
// import "fmt"
// type Adress struct{
// 	City string
// }
// type User struct{
// 	Name string
// 	Age int
// 	Adress Adress
// }
// func changeCity(u *User, newCity string){
// 	u.Adress.City=newCity
// }
// func main(){
// 	info:=User{
// 		Name: "Ali",
// 		Age: 20,
// 		Adress: Adress{
// 			City: "Dushanbe",
// 		},
// 	}
// 	fmt.Printf("%s живет в городе %s\n", info.Name, info.Adress.City)
// 	changeCity(&info,"New York")
// 	fmt.Printf("%s живет в городе %s\n", info.Name, info.Adress.City)
// }

// // Task5
// package main
// import "fmt"

// type User struct{
// 	Name string
// 	Age int
// }
// func growAll(users []User){
// 	for i:=0; i<len(users);i++{
// 		users[i].Age++
// 	}
// }
// func main(){
// 	users:=[]User{
// 		{Name:"Ali", Age:20},
// 		{Name:"Umed", Age:23},
// 		{Name:"Zafar", Age:19},
// 	}
// 	fmt.Println(users)
// 	growAll(users)
// 	fmt.Println(users)
// }

// // Task6
// package main
// import "fmt"

// type User struct{
// 	Name string
// 	Age int
// }
// func findOldest(users []User) User {
//     oldest := users[0]
//     for i := 1; i < len(users); i++ {
//         if users[i].Age > oldest.Age {
//             oldest = users[i]
//         }
//     }
//     return oldest
// }
// func main(){
// 	users:=[]User{
// 		{Name:"Ali", Age:20},
// 		{Name:"Umed", Age:23},
// 		{Name:"Zafar", Age:19},
// 	}
// 	oldest:=findOldest(users)
// 	fmt.Println(oldest)
// }