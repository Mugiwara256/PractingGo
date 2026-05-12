// package main

// import "fmt"

// func main() {
// 	var n int 
// 	fmt.Scan(&n)
// 	a:= n / 100 % 10
// 	b:= n / 10 % 10
// 	c:= n % 10
// 	if a!=b && b!=c {
// 		fmt.Println("YES")
// 	}else{
// 		fmt.Println("NO")
// 	}
// }

// package main

// import "fmt"

// func main() {
//     var n int
//     fmt.Scan(&n)

//     if n < 10 {
//         fmt.Println(n)
//     } else if n < 100 {
//         fmt.Println(n / 10)
//     } else if n < 1000 {
//         fmt.Println(n / 100)
//     } else if n < 10000 {
//         fmt.Println(n / 1000)
//     } else {
//         fmt.Println(n / 10000)
//     }
// }

// package main

// import "fmt"

// func main() {
// 	var n int 
// 	fmt.Scan(&n)
// 	a:= n / 100000 % 10
// 	b:= n / 10000 % 10
// 	c:= n / 1000 % 10
// 	d:= n / 100 % 10
// 	i:= n / 10 % 10
// 	f:= n % 10

// 	if ((a+b+c) == (d+i+f)){
// 		fmt.Println("YES")
// 	}else{
// 		fmt.Println("NO")
// 	}
// }


// package main

// import "fmt"

// func main() {
// 	var n int 
// 	fmt.Scan(&n)
// 	if (n%400==0) {
// 		fmt.Println("YES")
// 	}else if (n%4==0 && n%100!=0){
// 		fmt.Println("YES")
// 	}else{
// 		fmt.Println("NO")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	name:="Mugiwara"
// 	var age int
// 	age=20
// 	var isCoding bool
// 	isCoding=true
// 	fmt.Println(name, age, isCoding)
// }

// package main
// import "fmt"
// func main(){
// 	const City string = "New York"
// 	var userAge int
// 	fmt.Print("Введите ваш возраст:")
// 	fmt.Scan(&userAge)
// 	fmt.Println("Вам",userAge,"лет, и вы живете в городе",City)
// }

// package main
// import "fmt"
// func main(){
// 	var userAge int
// 	fmt.Print("Введите ваш возраст:")
// 	fmt.Scan(&userAge)
// 	if userAge<13{
// 		fmt.Println("Тебе лучше поиграть в Minecraft")
// 	}else if userAge>=13 && userAge<18{
// 		fmt.Println("Смотришь аниме или играешь в шахматы?")
// 	}else{
// 		fmt.Println("Добро пожаловать во взрослую жизнь!")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	fmt.Print("Введите целое число:")
// 	var a int
// 	fmt.Scan(&a)
// 	fmt.Print("Введите дробное число:")
// 	var b float64
// 	fmt.Scan(&b)
// 	result:=float64(a)+b
// 	fmt.Println(result)
// }

// package main
// import "fmt"
// func main(){
// 	const minPrice=500
// 	var price float64
// 	fmt.Print("Введите сумму покупки:")
// 	fmt.Scan(&price)
// 	var coupon string
// 	fmt.Print("У вас есть скидочный купон? Напишите 'Да' если есть!:")
// 	answer:="Да"
// 	fmt.Scan(&coupon)
// 	if price>=minPrice || coupon==answer{
// 		fmt.Println("Скидка применена!")
// 	}else{
// 		fmt.Println("К сожалению, скидки нет")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	const minAge=18
// 	const minMoney=500.50
// 	var name string
// 	var age int
// 	var money float64
// 	fmt.Print("Введите ваше имя: ")
// 	fmt.Scan(&name)
// 	fmt.Print("Введите ваш возраст: ")
// 	fmt.Scan(&age)
// 	if age<minAge{
// 		fmt.Println(name,"Иди и смоти мультики")
// 		return
// 	}
// 	fmt.Print("Сколько у вас денег? ")
// 	fmt.Scan(&money)
// 	if money>=minMoney{
// 		fmt.Print("Добро пожаловать ",name,"! Проходите в VIP-зал")
// 	}else{
// 		fmt.Print("Проходи ",name,",но только к барной стойке.")
// 	}
// }



// package main

// import (
// 	"errors"
// 	"fmt"
// )

// type Payment struct {
// 	ID     string
// 	UserID string
// 	Amount float64
// 	Status string
// }

// func Validate(p Payment) error {
// 	if p.Amount <= 0 {
// 		return fmt.Errorf("payment %s: amount must be greater than 0", p.ID)
// 	}

	// validStatuses := []string{"new", "success", "failed"}
	// isValid := false
	// for _, s := range validStatuses {
	// 	if p.Status == s {
	// 		isValid = true
	// 		break
	// 	}
// 	}

// 	if !isValid {
// 		return fmt.Errorf("payment %s: invalid status %s", p.ID, p.Status)
// 	}

// 	return nil
// }

// func ProcessPayments(payments []Payment) (float64, []error) {
// 	var total float64
// 	var errs []error

// 	for _, p := range payments {
// 		if err := Validate(p); err != nil {
// 			errs = append(errs, err)
// 			continue
// 		}

// 		if p.Status == "success" {
// 			total += p.Amount
// 		}
// 	}

// 	return total, errs
// }

// func main() {
// 	payments := []Payment{
// 		{ID: "1", UserID: "u1", Amount: 100.50, Status: "success"},
// 		{ID: "2", UserID: "u2", Amount: -50.00, Status: "success"},
// 		{ID: "3", UserID: "u3", Amount: 200.00, Status: "new"},
// 		{ID: "4", UserID: "u4", Amount: 50.00, Status: "failed"},
// 		{ID: "5", UserID: "u5", Amount: 300.25, Status: "success"},
// 		{ID: "6", UserID: "u6", Amount: 10.00, Status: "invalid"},
// 	}

// 	total, errs := ProcessPayments(payments)

// 	fmt.Printf("Total success amount: %.2f\n", total)
// 	if len(errs) > 0 {
// 		fmt.Println("Errors encountered:")
// 		for _, err := range errs {
// 			fmt.Printf("- %v\n", err)
// 		}
// 	}
// }