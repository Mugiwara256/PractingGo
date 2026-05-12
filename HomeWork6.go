// // Task1
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type User struct{
// 	ID int
// 	Name string
// 	Age int
// }
// func Adult(u []User)([]User, error){
// 	newAdultSlice:=make([]User, 0)
// 	if len(u)==0{
// 		return nil, errors.New("ошибка: пустой слайс")
// 	}
// 	for _, value:=range u{
// 		if value.Age>=18{
// 			newAdultSlice=append(newAdultSlice, value)
// 		}
// 	}
// 	if len(newAdultSlice)==0{
// 		return nil,errors.New("ошибка: нет совершелетних пользователей ")
// 	}
// 	return newAdultSlice, nil
// }
// func main(){
// 	slice:=[]User{
// 		{1, "Ali", 17},
// 		{2, "Vali", 2},
// 		{3, "Said", 2},
// 		{4, "Muhammad", 15},
// 		{5, "Samir", 18},
// 	}
// 	result, err:=Adult(slice)
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(result)
// 	}
// }

// // Task2
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type Product struct{
// 	ID int
// 	Name string
// 	Price float64
// }
// func CountProductMoreMinPrice(products []Product, minPrice float64)(int, error){
// 	if len(products)==0{
// 		return 0, errors.New("ошибка: список пустой")
// 	}
// 	if minPrice<0{
// 		return 0, errors.New("ошибка: минимальная цена не может быть отрицательной")
// 	}
// 	count:=0
// 	for _, value:=range products{
// 		if value.Price<0{
// 			return 0, fmt.Errorf("ошибка: продукт с ID: %d имеет отрицательную цену", value.ID)
// 		}
// 		if value.Price>minPrice{
// 			count++
// 		}
// 	}
// 	return count, nil
// }
// func main(){
// 	products:=[]Product{
// 		{1, "Phone", 1000.0},
// 		{2, "Mouse", 150.0},
// 		{3, "Keyboard", 300},
// 	}
// 	minPrice:=200.0
// 	result, err:=CountProductMoreMinPrice(products, minPrice)
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(result)
// 	}
// }

// // Task3
// package main

// import (
// 	"fmt"
// )
// type Student struct{
// 	ID int
// 	Name string
// 	Score int
// }
// func ValidStud(s Student)(error){
// 	if s.Name==""{
// 		return  fmt.Errorf("ошибка: у студента с ID %d пустое имя", s.ID)
// 	}
// 	if s.Score<0 || s.Score>100{
// 		return  fmt.Errorf("ошибка: у студента с ID %d не корректные баллы", s.ID)
// 	}
// 	return nil
// }
// func ProcessStudent(s []Student)([]Student, []error){
// 	var passed []Student
// 	var errs []error
// 	for _, value:=range s{
// 		err:=ValidStud(value)
// 		if err!=nil{
// 			errs = append(errs, err)
// 			continue
// 		}
// 		if value.Score>=60{
// 			passed = append(passed, value)

// 		}
// 	}
// 	return passed, errs
// }
// func main(){
// 	studentsSlice:=[]Student{
// 		{1, "Ali", 75},
// 		{2, "", 80},
// 		{3, "Vali", 40},
// 		{4, "Umed", 90},
// 	}
// 	passed, errs:=ProcessStudent(studentsSlice)
// 	if len(passed)>0{
// 		for _, value:=range passed{
// 			fmt.Printf("ID:%d Name:%s Score:%d\n", value.ID, value.Name, value.Score )
// 		}
// 	}else{
// 		println("[]")
// 	}
// 	fmt.Println("\nErrors:")
// 	if len(errs)>0{
// 		fmt.Printf("%v\n", errs)
// 	}else{
// 		fmt.Printf("[]")
// 	}
// }

// // Task4
// package main

// import "fmt"
// type Order struct{
// 	ID int
// 	ClientName string
// 	Amount float64
// 	Status string
// }
// func ValidationOrder(o Order)(error){
// 	if o.ClientName==""{
// 		return fmt.Errorf("ошибка: заказ с ID %d, имя посетителя пуст!\n", o.ID)
// 	}
// 	if o.Amount<=0{
// 		return fmt.Errorf("ошибка: заказ с ID %d, имеет некорректное количество\n", o.ID)
// 	}
// 	if o.Status!="new" && o.Status!="done" && o.Status!="cancelled"{
// 		return fmt.Errorf("ошибка: заказ с ID %d, статус не соответсвует", o.ID )
// 	}
// 	return nil
// }

// func AnalizOrder(o []Order)(int, int, float64, []error){
// 	doneCnt:=0
// 	cancelCnt:=0
// 	doneSum:=0.0
// 	var errs []error
// 	for _, value:=range o {
// 		err:=ValidationOrder(value)
// 		if err!=nil{
// 			errs=append(errs, err)
// 			continue
// 		}
// 		if value.Status=="done"{
// 			doneCnt++
// 			doneSum+=value.Amount
// 		}else if value.Status=="cancelled"{
// 			cancelCnt++
// 		}
// 	}
// 	return doneCnt, cancelCnt, doneSum, errs
// }

// func main(){
// 	orders:=[]Order{
// 		{1, "Ali", 100, "done"},
// 		{2, "",200 , "new"},
// 		{3, "Vali",150, "cancelled"},
// 		{4, "Umed",300, "done"},
// 		{5, "Salim",-50, "done"},
// 	}
// 	doneCnt, cancelCnt, doneSum, errs := AnalizOrder(orders)
// 	fmt.Printf("DoneCount: %d\n", doneCnt)
// 	fmt.Printf("CancelledCount: %d\n", cancelCnt)
// 	fmt.Printf("DoneSum: %f\n", doneSum)
// 	fmt.Println("Errors:")
// 	if len(errs)>0{
// 		for _, value:=range errs{
// 			fmt.Println(value)
// 		}
// 	}else{
// 		fmt.Println("[]")
// 	}
// }

