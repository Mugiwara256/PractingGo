// package main
// import "fmt"
// type Account struct{
// 	Owner string
// 	Balance float64
// }
// func (a Account)ShowBalance(){
// 	fmt.Printf("У %s на счету %.2f денег\n", a.Owner,a.Balance)
// }
// func (a *Account)Deposit(amount float64){
// 	a.Balance=a.Balance+amount
// }
// func (a *Account)Withdraw(amount float64){
// 	if a.Balance>=amount{
// 		a.Balance-=amount
// 		fmt.Printf("Списано %.2f\n",amount)
// 	}else{
// 		fmt.Printf("На счету не хватает денег!\n")
// 	}
// }
// func main(){
// 	myAcc:=Account{
// 		Owner: "Ali",
// 		Balance: 500.50,
// 	}
// 	myAcc.ShowBalance()
// 	myAcc.Deposit(100.50)
// 	myAcc.ShowBalance()
// 	myAcc.Withdraw(400)
// 	myAcc.ShowBalance()
// }

// package main

// import "fmt"

// type User struct {
// 	Name string
// 	Age  int
// }

// type Formatter interface {
// 	Format(u User) string
// }

// type SimpleFormatter struct{}

// func (sf SimpleFormatter) Format(u User) string {
// 	return fmt.Sprintf("%s (%d years old)", u.Name, u.Age)
// }

// func FormatUsers(users []User, f Formatter) []string {
// 	result := make([]string, len(users))
// 	for i, user := range users {
// 		result[i] = f.Format(user)
// 	}
// 	return result
// }

// func main() {
// 	users := []User{
// 		{Name: "Ali", Age: 20},
// 		{Name: "Suhrob", Age: 25},
// 	}

// 	sf := SimpleFormatter{}
// 	formatted := FormatUsers(users, sf)

// 	for _, s := range formatted {
// 		fmt.Println(s)
// 	}
// }