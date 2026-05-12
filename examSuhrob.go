// // Task1
// package main

// import (
// 	"fmt"
// 	"strings"
// )

// type Operation interface {
// 	Apply(s string) string
// }

// type Upper struct{}
// func (u Upper) Apply(s string) string {
// 	s = strings.ToUpper(s)
// 	return s
// }

// type AddPrefix struct{}
// func (a AddPrefix)Apply(s string)string{
// 	return "Hello"+s
// }
// func ApplyAll(data []string, op Operation)[]string{
// 	var newSlice []string
// 	for _, value:= range data{
// 		newSlice = append(newSlice, op.Apply(value))
// 	}
// 	return newSlice
// }

// func main(){
// 	slice:=[]string{"go", "lang"}
// 	fmt.Println(ApplyAll(slice, AddPrefix{}))
// 	fmt.Println(ApplyAll(slice, Upper{}))

// }

// // Task2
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

// // Task3

// package main

// import(
// 	"fmt"
// 	"errors"
// )

// type Logger interface{
// 	Log(message string)error
// }

// type FileLogger struct{
// 	Logs []string
// }

// func (f *FileLogger) Log(message string) error {
// 	f.Logs = append(f.Logs, message)
// 	return nil
// }

// type DBLogger struct{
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
// 	for _, value := range loggers {
// 		err := value.Log(message)
// 		if err != nil {
// 			errs = append(errs, err)
// 		}
// 	}
// 	return errs
// }

// func main(){
// 	a:=&FileLogger{}
// 	b:=&DBLogger{}
// 	loggers := []Logger{a, b}
// 	errs := LogAll(loggers, "test565656")
// 	fmt.Println("Errors:", errs)
// 	fmt.Println("Filogs:", a.Logs)
// 	fmt.Println("Dblogs", b.Logs)
// }

