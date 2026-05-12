// // Task1
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main(){
// 	myNow:=time.Now()

// 	year:=myNow.Year()
// 	month:=myNow.Month()
// 	day:=myNow.Day()
// 	hour:=myNow.Hour()
// 	minutes:=myNow.Minute()

// 	fmt.Println("Текущий год:",year)
// 	fmt.Println("Месяц:",month)
// 	fmt.Println("День:",day)
// 	fmt.Println("Час:",hour)
// 	fmt.Println("Минута:",minutes)
// }

// // Task2
// package main

// import (
// 	"fmt"
// 	"time"
// )
// func main(){
// 	now:=time.Now()
// 	layout:="02.01.2006 15:04:05"
// 	res:=now.Format(layout)
// 	fmt.Println(res)
// }

// // Task3
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main(){
// 	now:=time.Now()
// 	nowWeak:=now.Weekday()

// 	fmt.Println("Сейчас неделя:", nowWeak)
// 	if nowWeak==time.Saturday || nowWeak==time.Sunday{
// 		fmt.Println("Выходной")
// 	}else{
// 		fmt.Println("Рабочий день")
// 	}
// }

// // Task4
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main(){
// 	var n int
// 	fmt.Print("Введите дни:")
// 	fmt.Scan(&n)
// 	nowTime:=time.Now()
// 	layout:="02.01.2006"
// 	nextData:=nowTime.AddDate(0, 0, n)
// 	fmt.Printf("Дата через %d дней:\n", n)
// 	fmt.Println(nextData.Format(layout))
// }

// // Task5
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main(){
// 	birthdate:=time.Date(2006, time.March, 25, 0, 0, 0, 0, time.Local)
// 	now:=time.Now()
// 	diff:=now.Sub(birthdate)

// 	dayPassed:=int(diff.Hours()/24)
// 	fmt.Printf("С даты рождения (%s) прошло дней: %d\n",
// 		birthdate.Format("02.01.2006"), dayPassed)
// }

// // Task6
// package main

// import (
// 	"fmt"
// 	"time"
// )
// func main(){
// 	date1:=time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
// 	date2:=time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC)
// 	layout:="02.01.2006"
// 	fmt.Println("Первая дата:", date1.Format(layout))
// 	fmt.Println("Вторая дата:", date2.Format(layout))

// 	if date1.Before(date2){
// 		fmt.Println("Первая дата раньше")
// 	}
// 	if date2.Before(date1){
// 		fmt.Println("Вторая дата раньше")
// 	}
// 	if date2.After(date1){
// 		fmt.Println("Вторая дата позже")
// 	}
// 	if date1.After(date2){
// 		fmt.Println("Первая дата позже")
// 	}
// 	if date1.Equal(date2){
// 		fmt.Println("Даты равны")
// 	}
// }

// // Task7
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	var input string
// 	fmt.Print("Введите дату в формате ГГГГ-ММ-ДД: ")
// 	fmt.Scan(&input)
// 	layout := "2006-01-02"
// 	t, _ := time.Parse(layout, input)
// 	fmt.Printf("Год: %d\n", t.Year())
// 	fmt.Printf("Месяц: %s\n", t.Month())
// 	fmt.Printf("День: %d\n", t.Day())
// }

