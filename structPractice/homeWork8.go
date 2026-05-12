// // Task4 from practice in class

// package main

// import (
// 	"fmt"
// )

// type Order struct{
// 	ID int
// 	UserID int
// 	Amount int
// 	Status string
// }

// func GetSuccessfulOrders(orders []Order)[]Order{
// 	var filtred []Order
// 	for _, value:=range orders{
// 		if value.Status=="success"{
// 			filtred=append(filtred, value)
// 		}
// 	}
// 	return filtred
// }

// func TotalAmountByUser(orders []Order)map[int]int{
// 	totals:=make(map[int]int)
// 	for _, value:=range orders{
// 		totals[value.UserID]+=value.Amount
// 	}
// 	return totals
// }

// func main(){
// 	orders := []Order{
// 		{1, 10, 100, "success"},
// 		{2, 20, 50, "failed"},
// 		{3, 10, 200, "success"},
// 		{4, 30, 300, "success"},
// 	}
// 	success:=GetSuccessfulOrders(orders)
// 	fmt.Println("Успешные заказы:", success)
// 	result:=TotalAmountByUser(orders)
// 	fmt.Println("Суммы по пользователям:", result)
// }

// // Task1
// package main

// import (
// 	"fmt"
// 	"strings"
// )

// type User struct{
// 	ID int
// 	Username string
// }

// func AddUser(users []User, id int, username string)([]User , error){
// 	noSpace:=strings.TrimSpace(username)
// 	toLow:=strings.ToLower(noSpace)
// 	if toLow==""{
// 		return nil, fmt.Errorf("ошибка: username пустой!")
// 	}
// 	if len(toLow)<3{
// 		return nil, fmt.Errorf("ошибка: username слишком короткий!")
// 	}
// 	for _, value:=range users{
// 		if toLow==value.Username || id==value.ID {
// 			return nil, fmt.Errorf("ошибка: такой username или ID уже существует!")
// 		}
// 	}
// 	newUser:=User{ID: id, Username: toLow}
// 	users=append(users, newUser)
// 	return users, nil
// }

// func main(){
// 	users:=[]User{
// 		{1, "ali"},
// 		{2, "umed"},
// 		{3, "suhrob"},
// 	}
// 	updateUser, err:=AddUser(users, 4, "SUHROB")
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(updateUser)
// 	}
// }

// Task2
// package main

// import "fmt"

// func DifferenceUnique(a, b []int)[]int{
// 	inB:=make(map[int]bool)
// 	for _, value:=range b{
// 		inB[value]=true
// 	}
// 	var res []int
// 	inA:=make(map[int]bool)
// 	for _, value:=range a{
// 		if inB[value]==false && inA[value]==false{
// 			res=append(res, value)
// 			inA[value]=true
// 		}
// 	}
// 	return res
// }
// func main(){
// 	a:=[]int{1, 2, 2, 3, 4, 5, 5, 6}
// 	b:=[]int{2, 4, 7}
// 	rst:=DifferenceUnique(a, b)
// 	fmt.Println(rst)
// }

// // Task3
// package main

// import (
// 	"fmt"
// 	"strings"
// )

// type Profile struct{
// 	Name string
// 	Email string
// 	Age int
// }
// func UpdateProfile(p *Profile, name string, email string, age int)error{
// 	if p==nil{
// 		return fmt.Errorf("профиль пуст")
// 	}
// 	noSpaceName:=strings.TrimSpace(name)
// 	noSpaceEmail:=strings.TrimSpace(email)
// 	toLowEmail:=strings.ToLower(noSpaceEmail)
// 	if noSpaceName==""{
// 		return fmt.Errorf("name не должно быть пустым")
// 	}
// 	if strings.Contains(toLowEmail , "@")==false{
// 		return fmt.Errorf("некорректный email")
// 	}
// 	if age<1 || age>120{
// 		return fmt.Errorf("некорректный age")
// 	}
// 	p.Name=noSpaceName
// 	p.Email=toLowEmail
// 	p.Age=age
// 	return nil
// }
// func main(){
// 	profile := Profile{Name: "Ali", Email: "ali@mail.com", Age: 20}
// 	err:=UpdateProfile(&profile, "Suhrob", "hello@gmail.com", 30)
// 	if err!=nil{
// 		fmt.Println("ошибка:", err)
// 	}else{
// 		fmt.Println("обновленный профиль:", profile)
// 	}
// }

// // Task4
// package main

// import "fmt"


// type Order struct{
// 	ID int
// 	UserID int
// 	Amount int
// 	Status string
// }
// func BuildUserStats(orders []Order) map[int]map[string]int{
// 	statistic:=make(map[int]map[string]int)
// 	for _, value:=range orders{
// 		if statistic[value.UserID]==nil{
// 			statistic[value.UserID]=make(map[string]int)
// 		}
// 		statistic[value.UserID][value.Status]+=value.Amount
// 	}
// 	return statistic
// }
// func main(){
// 	orders:=[]Order{
// 		{1, 10 , 100, "success"},
// 		{2, 10, 50,"failed"},
// 		{3, 20, 300, "success"},
// 		{4, 10, 200, "success"},
// 	}
// 	res:=BuildUserStats(orders)
// 	fmt.Println(res)
// }

// package main

// import (
// 	"errors"
// 	"fmt"
// )

// type Logger interface {
// 	Log(message string) error
// }

// type FileLogger struct {
// 	Logs []string
// }

// func (f *FileLogger) Log(message string) error {
// 	f.Logs = append(f.Logs, message)
// 	return nil
// }

// type DBLogger struct {
// 	Logs []string
// }

// func (d *DBLogger) Log(message string) error {
// 	if len(message) < 5 {
// 		return errors.New("message too short")
// 	}
// 	d.Logs = append(d.Logs, message)
// 	return nil
// }

// func LogAll(loggers []Logger, message string) []error {
// 	var errs []error
// 	for _, l := range loggers {
// 		err := l.Log(message)
// 		if err != nil {
// 			errs = append(errs, err)
// 		}
// 	}
// 	return errs
// }

// func main() {
// 	f := &FileLogger{}
// 	d := &DBLogger{}
	
// 	loggers := []Logger{f, d}
	
// 	errs := LogAll(loggers, "test")
	
// 	fmt.Println("Errors:", errs)
// 	fmt.Println("FileLogs:", f.Logs)
// 	fmt.Println("DBLogs:", d.Logs)
// }