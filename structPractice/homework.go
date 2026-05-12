// // Task1
// package main
// import "fmt"
// type User struct{
// 	Name string
// 	Age int
// }
// func findAdults(users []User)[]User{
// 	var adults []User
// 	for _ , u:=range users{
// 		if u.Age>=18{
// 			adults=append(adults, u)
// 		}
// 	}
// 	return adults
// }

// func main(){
// 	group:=[]User{
// 		{Name:"Ali", Age:17},
// 		{Name:"Umed", Age:23},
// 		{Name:"Zafar", Age:15},
// 	}
// 	result:=findAdults(group)
// 	fmt.Println(result)
// }

// // Task2
// package main
// import "fmt"
// type User struct{
// 	Name string
// 	Age int
// }

// func increaseMinors(users []User){
// 	for i:=0; i<len(users);i++{
// 		if users[i].Age<18{
// 			users[i].Age++
// 		}
// 	}
// }
// func main(){
// 	group:=[]User{
// 		{Name:"Ali", Age:17},
// 		{Name:"Umed", Age:23},
// 		{Name:"Zafar", Age:15},
// 	}
// 	fmt.Println(group)
// 	increaseMinors(group)
// 	fmt.Println(group)
// }


// // Task3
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

// func countFromCity(users []User, city string)int{
// 	cnt:=0
// 	for _, u:= range users{
// 		if u.Adress.City==city{
// 			cnt++
// 		}
// 	}
// 	return cnt
// }

// func main(){
// 	group := []User{
//         {Name: "Ali", Age: 17, Adress: Adress{City: "Dushanbe"}},
//         {Name: "Umed", Age: 23, Adress: Adress{City: "Dushanbe"}},
//         {Name: "Zafar", Age: 15, Adress: Adress{City: "New York"}},
//         {Name: "Amir", Age: 20, Adress: Adress{City: "Dushanbe"}},
//         {Name: "Ahmad", Age: 33, Adress: Adress{City: "London"}},
//     }
// 	target:="Dushanbe"
// 	result:=countFromCity(group, target)
// 	fmt.Println(result)
// }

// 

// // Task5
// package main
// import "fmt"
// type Address struct {
// 	City string
// }
// type User struct {
// 	Name    string
// 	Age     int
// 	Address Address
// }
// func renameAll(users []*User, newName string) {
// 	for _, u := range users {
// 		u.Name = newName
// 	}
// }
// func main() {
// 	users := []*User{
// 		{Name: "Ali", Age: 20},
// 		{Name: "Umed", Age: 23},
// 		{Name: "Zafar", Age: 19},
// 	}

// 	renameAll(users, "Suhrob")

// 	for _, u := range users {
// 		fmt.Printf("Name: %s, Age: %d\n", u.Name, u.Age)
// 	}
// }

// // Task6
// package main
// import "fmt"
// type User struct {
// 	Name string
// 	Age  int
// }
// func getAverageAge(users []User) float64 {
// 	if len(users) == 0 {
// 		return 0
// 	}

// 	var sum int
// 	for _, u := range users {
// 		sum += u.Age
// 	}

// 	return float64(sum) / float64(len(users))
// }
// func main() {
// 	group := []User{
// 		{Name: "Ali", Age: 20},
// 		{Name: "Umed", Age: 24},
// 	}

// 	fmt.Println(getAverageAge(group))
// }