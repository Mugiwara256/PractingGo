// // Task1
// package main

// import "fmt"

// type Notifier interface{
// 	Send(message string)error
// }

// type EmailNotifier struct{}
// func (e EmailNotifier)Send(message string)error{
// 	fmt.Println("Email:Отправка сообщения:", message)
// 	return nil
// }
// type SMSNotifier struct{}
// func (s SMSNotifier)Send(message string)error{
// 	fmt.Println("SMS:Отправка сообщения:",message)
// 	return nil
// }
// type TelegramNotifier struct{}
// func (t TelegramNotifier)Send(message string)error{
// 	fmt.Println("Telegram:Отправка сообщения:", message)
// 	return nil
// }

// func Notify(n Notifier, message string){
// 	err:=n.Send(message)
// 	if err!=nil{
// 		fmt.Println("Ошибка при отправке", err)
// 		return
// 	}
// }
// func main(){
// 	email:=EmailNotifier{}
// 	sms:=SMSNotifier{}
// 	tg:=TelegramNotifier{}
// 	fmt.Println("Запуск уведослений")
// 	Notify(email, "У вас новое сообщение в почте")
// 	Notify(sms, "Ваг код проверки : 1725")
// 	Notify(tg, "У вас новое уведомление")
// }

// // Task2
// package main

// import (
// 	"errors"
// 	"fmt"
// 	"strings"
// 	"unicode"
// )
// type Validator interface{
// 	Validate(value string)error
// }

// type EmailValidator struct{}
// func(e EmailValidator)Validate(value string)error{
// 	if strings.Contains(value, "@")==false{
// 		return errors.New("email должен содержать '@'")
// 	}
// 	if len(value)<5{
// 		return errors.New("email слишком короткий (мин=5)")
// 	}
// 	return nil
// }

// type PasswordValidator struct{}
// func (p PasswordValidator)Validate(value string)error{
// 	if len(value)<6{
// 		return errors.New("Пароль слишком короткий (мин=6)")
// 	}
// 	runesDig:=[]rune(value)
// 	for _, value:=range runesDig{
// 		if unicode.IsDigit(value)==false{
// 			return errors.New("Пароль должен содержать хотябы одну цифру")
// 		}
// 	}
// 	return nil
// }
// type UserNameValidator struct{}
// func(u UserNameValidator)Validate(value string)error{
// 	valueNoSpace:=strings.TrimSpace(value)
// 	if len(valueNoSpace)==0{
// 		return errors.New("Имя не может быть пустым")
// 	}
// 	if len(valueNoSpace)<3{
// 		return errors.New("Имя пользователя слишком короткий (мин=3)")
// 	}
// 	return nil
// }

// func ValidateInput(v Validator, value string){
// 	err:=v.Validate(value)
// 	if err!=nil{
// 		fmt.Println("Ошибка валидации:", err)
// 	}else{
// 		fmt.Println("Значение прошло валидацию:", value)
// 	}
// }

// func main(){
// 	emailValid:=EmailValidator{}
// 	passValid:=PasswordValidator{}
// 	nameValid:=UserNameValidator{}

// 	fmt.Println("Проверка email")
// 	ValidateInput(emailValid, "tst@")
// 	ValidateInput(emailValid, "wertyuiop")
// 	ValidateInput(emailValid, "ertyuiop@gmail.com")

// 	fmt.Println("Проверка Пароля")
// 	ValidateInput(passValid, "qwerty")
// 	ValidateInput(passValid, "12345")
// 	ValidateInput(passValid, "pass123")

// 	fmt.Println("Проверка Юзернейма")
// 	ValidateInput(nameValid, "")
// 	ValidateInput(nameValid, "Su")
// 	ValidateInput(nameValid, "Suhrob")
// }

// // Task3
// package main

// import "fmt"

// type Filter interface{
// 	Apply(nums []int)[]int
// }

// type EvenFilter struct{}
// func (e EvenFilter)Apply(nums []int)[]int{
// 	var result []int
// 	for _, value:=range	nums{
// 		if value%2==0{
// 			result = append(result, value)
// 		}
// 	}
// 	return result
// }

// type OddFilter struct{}
// func (e OddFilter)Apply(nums []int)[]int{
// 	var resultOdd []int
// 	for _, value:=range	nums{
// 		if value%2!=0{
// 			resultOdd = append(resultOdd, value)
// 		}
// 	}
// 	return resultOdd
// }

// type PositiveFilter struct{}
// func (e PositiveFilter)Apply(nums []int)[]int{
// 	var resultPos []int
// 	for _, value:=range	nums{
// 		if value%2!=0{
// 			resultPos = append(resultPos, value)
// 		}
// 	}
// 	return resultPos
// }

// func ProcessFilter(f Filter, nums []int){
// 	res:=f.Apply(nums)
// 	fmt.Println("Результат:",res)
// }

// func main(){
// 	numbers:=[]int{1, -2, 3, 4, -5}
// 	even := EvenFilter{}
// 	odd := OddFilter{}
// 	pos := PositiveFilter{}
// 	fmt.Println("Входные данные:", numbers)
// 	fmt.Print("Even:")
// 	ProcessFilter(even, numbers)
// 	fmt.Print("Odd:")
// 	ProcessFilter(odd, numbers)
// 	fmt.Print("Positive:")
// 	ProcessFilter(pos, numbers)
// }

// // Task4
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type OrderProcessor interface{
// 	Process(order *Order)error
// }

// type Order struct{
// 	ID int
// 	Status string
// }

// type NewOrderProcessor struct{}
// func (n NewOrderProcessor)Process(order *Order)error{
// 	if order.Status!="new"{
// 		return errors.New("Статус не 'new'")
// 	}
// 	order.Status="processing"
// 	return nil
// }

// type CancelOrderProcessor struct{}
// func (c CancelOrderProcessor)Process(order *Order)error{
// 	if order.Status!="new" && order.Status!="processing"{
// 		return errors.New("нельзя отменить завершенный или отменный заказ")
// 	}
// 	order.Status="cancelled"
// 	return nil
// }

// type CompleteOrderProcessor struct{}
// func (com CompleteOrderProcessor)Process(order *Order)error{
// 	if order.Status!="processing"{
// 		return errors.New("Можно завешить только если статус заказа 'processing'")
// 	}
// 	order.Status="completed"
// 	return nil
// }

// func HandleOrder(p OrderProcessor, order *Order){
// 	err:=p.Process(order)
// 	if err!=nil{
// 		fmt.Println("Ошибак:",err)
// 	}else{
// 		fmt.Println("Успешно:", order.ID, order.Status)
// 	}
// }

// func main(){
// 	orderrr:=&Order{
// 		ID: 1,
// 		Status: "new",
// 	}
// 	newProc := NewOrderProcessor{}
// 	cancelProc := CancelOrderProcessor{}
// 	completeProc := CompleteOrderProcessor{}

// 	fmt.Println("Начальный статус:", orderrr.Status)
// 	HandleOrder(completeProc, orderrr)
// 	HandleOrder(newProc, orderrr)
// 	HandleOrder(completeProc, orderrr)
// 	HandleOrder(cancelProc, orderrr)
// }