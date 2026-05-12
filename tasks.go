// package main
// import "fmt"
// func main(){
//     var n int
//     fmt.Scan(&n)
//     a:=n/100%10
//     b:=n/10%10
//     c:=n%10
//     fmt.Println(c*100+b*10+a)
// }

// package main
// import "fmt"
// func main(){
// 	var k int
// 	fmt.Scan(&k)
// 	hour:=k/3600
// 	min:=(k%3600)/60
// 	fmt.Println("It is",hour, "hours", min, "minutes.")
// }

// package main
// import "fmt"
// func main(){
// 	var a,b,c float64
// 	fmt.Scan(&a, &b, &c)
// 	if a*a + b*b == c*c {
// 		fmt.Println("Прямоугольный")
// 	}else{
// 		fmt.Println("Непрямоугольный")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var a,b,c float64
// 	fmt.Scan(&a, &b, &c)
// 	if a+b>c || a+c>b || c+b>a{
// 		fmt.Println("Существует")
// 	}else{
// 		fmt.Println("Не существует")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var a, b float64
// 	fmt.Scan(&a, &b)
//     var res float64 = (a+b)/2
//     fmt.Println(res)
// }

// package main
// import "fmt"
// func main() {
//     var n int
//     fmt.Scan(&n)
//     count := 0
//     for i := 0; i < n; i++ {
//         var num int
//         fmt.Scan(&num)
//         if num == 0 {
//             count++
//         }
//     }
//     fmt.Println(count)
// }

// package main
// import "fmt"
// func main() {
// 	var n int
// 	fmt.Scan(&n)
// 	if n <= 0 {
// 		return
// 	}
// 	var min int
// 	var count int
// 	for i := 0; i < n; i++ {
// 		var current int
// 		fmt.Scan(&current)
// 		if i == 0 {
// 			min = current
// 			count = 1
// 		} else {
// 			if current < min {
// 				min = current
// 				count = 1
// 			} else if current == min {
// 				count++
// 			}
// 		}
// 	}
// 	fmt.Println(count)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	for i:=1;i<=n;i++{
// 		fmt.Println(i)
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	for i:=1; i<=n;i++{
// 		if i%2==0{
// 			fmt.Println(i)
// 		}
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	for i:=1; i<=n; i++{
// 		if i%2!=0{
// 			continue
// 		}
// 		fmt.Println(i)
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	sum:=0
// 	for i:=1; i<=n; i++{
// 		sum+=i
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	for i:=n ; i>=1;i--{
// 		fmt.Print(i," ")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var start,end int
// 	fmt.Scan(&start,&end)
// 	for i:=start; i<=end; i+=5{
// 		fmt.Print(i," ")
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for {
// 		var n int
// 		fmt.Scan(&n)
// 		if n==0{
// 			break
// 		}
// 	}
// 	fmt.Print("Цикл остановлен")
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	for n!=0{
// 		fmt.Scan(&n)
// 	}
// 	fmt.Print("Цикл остановлен")
// }

// package main
// import "fmt"
// func main(){
// 	sum:=0
// 	for {
// 		var n int
// 		fmt.Scan(&n)
// 		if n==0{
// 			break
// 		}
// 		sum+=n
// 	}
// 	fmt.Println(sum)
// }

// package main
// import "fmt"
// func main(){
// 	sum:=0
// 	cnt:=0
// 	for {
// 		var n int
// 		fmt.Scan(&n)
// 		if n==0{
// 			break
// 		}
// 		cnt++
// 		sum+=n
// 	}
// 	fmt.Println("Sum:",sum,"Count:",cnt)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	nums:=[]int{}
// 	for i:=0; i<n ; i++{
// 		var val int
// 		fmt.Scan(&val)
// 		nums = append(nums, val)
// 	}
// 	fmt.Println(len(nums))
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	nums:=[]int{}
// 	for i:=0; i<n;i++{
// 		var val int
// 		fmt.Scan(&val)
// 		if val%2==0{
// 			nums=append(nums, val)
// 		}
// 	}
// 	fmt.Println(nums, len(nums))
// }

//

// package main
// import "fmt"
// func fibonacci(n int) int {
// 	if n <= 1 {
// 		return n
// 	}
// 	a, b := 0, 1
// 	for i := 2; i <= n; i++ {
// 		a, b = b, a+b
// 	}
// 	return b
// }
// func main() {
// 	var n int
// 	fmt.Print("Введите порядковый номер числа: ")
// 	fmt.Scan(&n)

// 	fmt.Printf("Число Фибоначчи под номером %d: %d\n", n, fibonacci(n))
// }

// 0+1=1
// 1+1=2
// 1+2=3
// 2+3=5
// 3+5=8
// 5+8=13
// 8+13=21
// 13+21=34
// 21+34=55
// 34+55=89
// 0 1 2 3 5 8 13 21 34 55 89

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0 ; i<n; i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	max:=slice[0]
// 	maxIndex:=0
// 	for i:=1; i<len(slice);i++{
// 		if slice[i]>max{
// 			max = slice[i]
// 			maxIndex = i
// 		}
// 	}
// 	fmt.Print(max , maxIndex)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0; i<n ; i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	min:=slice[0]
// 	minIndex:=0
// 	for i:=1 ; i<n;i++{
// 		if slice[i]<min{
// 			min=slice[i]
// 			minIndex=i
// 		}
// 	}
// 	fmt.Println(min,minIndex)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0; i<n; i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	for i:=0; i<n/2;i++{
// 		slice[i], slice[n-1-i] = slice[n-1-i],slice[i]
// 	}
// 	fmt.Println(slice)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0;i<n;i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	for i:=0 ; i<n/2;i++{
// 		var temp int
// 		temp=slice[i]
// 		slice[i]=slice[n-1-i]
// 		slice[n-1-i]=temp
// 	}
// 	fmt.Println(slice)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0;i<n;i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	temp:=slice[n-1]
// 	for i:=n-1; i>0; i--{
// 		slice[i]=slice[i-1]
// 	}
// 	slice[0]=temp
// 	fmt.Println(slice)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]int{}
// 	for i:=0; i<n;i++{
// 		var val int
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	max:=slice[0]
// 	maxIndex:=0
// 	min:=slice[0]
// 	minIndex:=0
// 	for i:=1;i<n;i++{
// 		if slice[i]>max{
// 			max=slice[i]
// 			maxIndex=i
// 		}
// 		if slice[i]<min{
// 			min=slice[i]
// 			minIndex=i
// 		}
// 	}
// 	temp:=slice[maxIndex]
// 	slice[maxIndex]=slice[minIndex]
// 	slice[minIndex]=temp
// 	fmt.Println(slice)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	var sum float64
// 	salary:=[]float64{}
// 	for i:=0;i<n;i++{
// 		var val float64
// 		fmt.Scan(&val)
// 		salary=append(salary, val)
// 		sum+=val
// 	}
// 	var average float64
// 	cnt:=0
// 	average=sum/float64(n)
// 	for _, value:=range salary{
// 		if value>average{
// 			cnt++
// 		}
// 	}
// 	fmt.Println(cnt)
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=[]float64{}
// 	for i:=0; i<n;i++{
// 		var val float64
// 		fmt.Scan(&val)
// 		slice=append(slice, val)
// 	}
// 	for i:=0 ; i<n ; i++{
// 		for j:=i+1;j<n;i++{
// 			if slice[i]==slice[j]{
// 				fmt.Println("Yes")
// 			}else{
// 				fmt.Println("No")
// 			}
// 		}
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for floor := 1; floor <= 3; floor++ {
//     	for room := 1; room <= 5; room++ {
//         	fmt.Printf("Этаж %d, Квартира %d | ", floor, room)
//    		}
//     	fmt.Println()
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1;i<=3;i++{
// 		for j:=1;j<=4;j++{
// 			fmt.Println("Подход",i,"Повтороней",j)
// 		}
// 	}
// 	fmt.Println("Перерыв")
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1;i<=3;i++{
// 		for j:=1;j<=3;j++{
// 			fmt.Println(i,"+",j,"=",i+j)
// 		}
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1; i<=3; i++{
// 		for j:=1; j<=3;j++{
// 			fmt.Print(j," ")
// 		}
// 		fmt.Println()
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1;i<=3;i++{
// 		for j:=1;j<=3;j++{
// 			fmt.Print(i," ")
// 		}
// 		fmt.Println()
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for i:=4; i>=1; i--{
// 		for j:=1; j<=i;j++{
// 			fmt.Print(j," ")
// 		}
// 		fmt.Println()
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	for i:=1; i<=4;i++{
// 		for j:=1; j<=4; j++{
// 			if (i+j)%2==0{
// 				fmt.Print(1," ")
// 			}else{
// 				fmt.Print(0," ")
// 			}
// 		}
// 		fmt.Println()
// 	}
// }

// package main
// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	slice:=make([]int,n)
// 	for i:=0; i<n;i++{
// 		fmt.Scan(&slice[i])
// 	}
// 	found:=false
// 	for i:=0; i<n; i++{
// 		for j:=i+1;j<n;j++{
// 			if slice[i]==slice[j]{
// 				found=true
// 				break
// 			}
// 		}
// 		if found {
// 			break
// 		}
// 	}
// 	if found==true{
// 		fmt.Println("Yes")
// 	}else{
// 		fmt.Println("No")
// 	}
// }

// --------------------------------------Указатели , большая практика-------------------------------------------

// // Task1
// package main
// import "fmt"
// func main(){
// 	num:=10
// 	p:=&num
// 	*p=10*10
// 	fmt.Println(num)
// }

// // Task2
// package main
// import "fmt"
// func increment(n *int){
// 	*n+=1
// }
// func main(){
// 	counter:=5
// 	increment(&counter)
// 	increment(&counter)
// 	increment(&counter)
// 	fmt.Println(counter)
// }

// // Task3
// package main
// import "fmt"

// func swap(a *int , b *int){
// 	temp:=*a
// 	*a=*b
// 	*b=temp
// }
// func main(){
// 	x:=1
// 	y:=2
// 	swap(&x, &y)
// 	fmt.Println(x, y)
// }

// // Task4
// package main
// import "fmt"
// func SaveSquare(n *int){
// 	if n==nil{
// 		fmt.Println("Ошибка: получен пустой указатель")
// 		return
// 	}
// 	*n = *n * *n
// }
// func main(){
// 	x:=4
// 	SaveSquare(&x)
// 	fmt.Println(x)
// 	var y *int
// 	SaveSquare(y)
// 	fmt.Println(y)
// }

// // Task5
// package main
// import "fmt"
// func main(){
// 	a:=10
// 	b:=20
// 	ptr:=&a
// 	*ptr*=2
// 	ptr=&b
// 	*ptr+=5
// 	fmt.Println(a, b)
// }

// // Task6
// package main
// import "fmt"
// func main(){
// 	power:=100
// 	health:=50
// 	var modifier *int
// 	modifier=&power
// 	*modifier+=20
// 	modifier=&health
// 	if *modifier<100{
// 		*modifier=100
// 	}
// 	fmt.Println(power, health)
// }

// // Task7
// package main
// import "fmt"
// func MultiUpdate(val *int, steps int){
// 	for i:=0; i< steps; i++{
// 		*val+=10
// 	}
// }
// func main(){
// 	score:=0
// 	MultiUpdate(&score, 5)
// 	fmt.Println(score)
// }

// //Task8
// package main
// import "fmt"
// func main(){
// 	balance:=500
// 	totalWithdraw:=0
// 	Withdraw(200, &balance, &totalWithdraw)
// 	Withdraw(400, &balance, &totalWithdraw)
// 	Withdraw(100, &balance, &totalWithdraw)
// 	fmt.Printf("Общее снятие:%d\n", totalWithdraw)
// 	fmt.Printf("Остаток баланса:%d\n",balance)
// }
// func Withdraw(amount int, bal *int, withdraw *int){
// 	if amount>*bal{
// 		fmt.Println("Недостаточно средств")
// 		return
// 	}else{
// 		*bal=*bal-amount
// 		*withdraw+=amount
// 		fmt.Printf("Успешно снято:%d\n",*&amount)
// 	}

// }

// // Task9
// package main
// import "fmt"
// func main(){
// 	currentPassword:="1234"
// 	status:="activ"
// 	resetPassword(&currentPassword, &status, "qwerty")
// 	fmt.Println(currentPassword, status)
// }
// func resetPassword(pass *string, st *string, newPass string){
// 	*pass=newPass
// 	*st="password_cahged"
// }

// // Task10
// package main
// import "fmt"
// func main(){
// 	arr:=[3]int{1, 2, 3}
// 	UpdateArrayWithPointer(&arr)
// 	fmt.Println(arr)
// }
// func UpdateArray(a [3]int){
// 	a[0]=999
// }
// func UpdateArrayWithPointer(a *[3]int){
// 	(*a)[0] = 777
// }

// -------------------------------------------------Структура---------------------------------------------------

// // Task1
// package main
// import "fmt"
// func main(){
// 	p1:=Player{
// 		Name: "Suhrob",
// 		Score: 100,
// 	}
// 	LevelUp(&p1)
// 	fmt.Println(p1.Name, p1.Score)
// }
// type Player struct{
// 		Name string
// 		Score int
// 	}
// func LevelUp(p *Player){
// 	p.Score+=10
// }

// // Task2
// package main
// import "fmt"
// type Player struct{
// 	Name string
// 	Score int
// }
// func GiveBonus(p *Player, bonus int){
// 	if p==nil{
// 		fmt.Println("Игрок не найден")
// 		return
// 	}
// 	if bonus<0{
// 		fmt.Println("Бонус не может быть отрицателбным")
// 		return
// 	}
// 	p.Score+=bonus
// 	if p.Score>1000{
// 		p.Name="Pro "+p.Name
// 	}
// }
// func main(){
// 	p1:=Player{
// 		Name: "Suhrob",
// 		Score: 100,
// 	}
// 	GiveBonus(&p1, 901)
// 	fmt.Println(p1.Name, p1.Score)
// }

// --------------------------------------------------------Строки---------------------------------------------------------------------

// // Task1
// package main
// import "fmt"
// func main(){
// 	en:="Go"
// 	ru:="Го"
// 	fmt.Println(len(en) , len(ru))
// }

// // Task2
// package main
// import "fmt"
// func main(){
// 	s:="Hello"
// 	r:=[]rune(s)
// 	r[0]='h'
// 	s=string(r)
// 	fmt.Println(s)
// }

// // Test3
// package main
// import (
// 	"fmt"
// 	"bufio"
// 	"os"
// 	"unicode"
// )
// func main(){
// 	reader := bufio.NewReader(os.Stdin)
// 	text, _ := reader.ReadString('\n')
// 	textRunes:=[]rune(text)
// 	if unicode.IsUpper(textRunes[0]) && textRunes[len(textRunes)-1]=='.'{
// 		fmt.Println("Right")
// 	}
// 	fmt.Println("Right")
// }

// // Task4
// package main
// import "fmt"
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	textRunes:=[]rune(text)
// 	isPalindrome:=true
// 	n:=len(textRunes)
// 	for i:=0;i<n/2;i++{
// 		if textRunes[i]!=textRunes[n-1-i]{
// 			isPalindrome=false
// 			break
// 		}
// 	}
// 	if isPalindrome{
// 		fmt.Println("Палиндром")
// 	}else{
// 		fmt.Println("Нет")
// 	}

// }

// // Task5
// package main
// import (
// 	"fmt"
// 	"strings"
// )
// func main() {
// 	var x, s string
// 	fmt.Scan(&x, &s)
// 	result := strings.Index(x, s)
// 	fmt.Println(result)
// }

// // Task6
// package main
// import  "fmt"
// func main() {
//     var text string
//     fmt.Scan(&text)
//     runes := []rune(text)
//     var result []rune
//     for i := 0; i < len(runes); i++ {
//         if i % 2 != 0 {
//             result = append(result, runes[i])
//         }
//     }
//     fmt.Println(string(result))
// }

// // Task7
// package main
// import (
// 	"fmt"
// 	"strings"
// )
// func main() {
// 	var text string
// 	fmt.Scan(&text)
// 	runes := []rune(text)
// 	var result []rune
// 	for _, char := range runes {
// 		if strings.Count(text, string(char)) == 1 {
// 			result = append(result, char)
// 		}
// 	}

// 	fmt.Println(string(result))
// }

// // Task8
// package main
// import (
// 	"fmt"
// 	"unicode"
// 	"unicode/utf8"
// )
// func main() {
// 	var password string
// 	fmt.Scan(&password)
// 	if utf8.RuneCountInString(password) < 5 {
// 		fmt.Println("Wrong password")
// 		return
// 	}
// 	runes := []rune(password)
// 	for _, r := range runes {
// 		if !unicode.IsDigit(r) && !unicode.Is(unicode.Latin, r) {
// 			fmt.Println("Wrong password")
// 			return
// 		}
// 	}
// 	fmt.Println("Ok")
// }

// __________________________________________________Stepik 2.7___________________________________________________________

// // Task1
// package main

// import (
// 	"fmt"
// 	"math"
// )
// func main(){
// 	var a, b float64
// 	fmt.Scan(&a, &b)
// 	result:=math.Sqrt(a*a+b*b)
// 	fmt.Println(result)
// }

// // Task2
// package main

// import (
// 	"fmt"
// 	"strings"
// )
// func main() {
// 	var input string
// 	fmt.Scan(&input)
// 	chars := strings.Split(input, "")
// 	result := strings.Join(chars, "*")
// 	fmt.Println(result)
// }

// // Task3
// package main

// import (
// 	"fmt"
// )

// func main() {
// 	var s string
// 	fmt.Scan(&s)
// 	maxDigit := s[0]
// 	for i := 1; i < len(s); i++ {
// 		if s[i] > maxDigit {
// 			maxDigit = s[i]
// 		}
// 	}
// 	fmt.Printf("%c\n", maxDigit)
// }

// ____________________________PracticeInClass_____________________________________________________

// // Task1
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type Order struct{
// 	ID int
// 	Amount float64
// 	Status string
// }
// func OrderSlice(o []Order)([]Order, error){
// 	newOrderSlice:=make([]Order, 0)
// 	for _, value:=range o{
// 		if value.Status=="paid"{
// 			newOrderSlice=append(newOrderSlice, value)
// 		}
// 	}
// 	if len(newOrderSlice)==0{
// 		return nil, errors.New("Ошибка")
// 	}
// 	return newOrderSlice, nil
// }

// func main(){
// 	slices:=[]Order{
// 		{1, 100, "paid"},
// 		{2, 200, "new"},
// 		{3, 300, "paid"},
// 	}
// 	res, err:=OrderSlice(slices)
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(res, err)
// 	}
// }

// // Task2
// package main

// import (
// 	"errors"
// 	"fmt"
// )
// func CountLongWords(words []string, n int) (int, error) {
// 	if len(words) == 0 {
// 		return 0, errors.New("слайс пустой")
// 	}

// 	if n < 0 {
// 		return 0, errors.New("N не может быть негативным")
// 	}
// 	count := 0
// 	for _, word := range words {
// 		if len(word) > n {
// 			count++
// 		}
// 	}
// 	return count, nil
// }
// func main() {
// 	word:=[]string{"go", "golang" , "code", "hi"}
// 	n:=0
// 	result, err:=CountLongWords(word, n)
// 	if err!=nil{
// 		fmt.Println(err)
// 	}else{
// 		fmt.Println(result)
// 	}
// }

// Task3
// Задача 3

// Обработка платежей (без map)
// Создайте структуру Payment:
// ID
// UserID
// Amount
// Status ("new", "success", "failed")
// Нужно реализовать:
// 1. Функция валидации
// Проверяет:
// Amount > 0
// статус один из допустимых
// 👉 иначе вернуть ошибку
// 2. Основная функция обработки
// Принимает слайс платежей и:
// проходит по каждому платежу
// валидирует
// если ошибка → пропускает
// если Status == "success" → добавляет сумму в итог
// 👉 вернуть:
// общую сумму успешных платежей
// слайс ошибок
// 3. Дополнительное условие (важно)
// Нельзя:
// использовать map
// использовать сторонние библиотеки

// package main

// import (
// 	"errors"
// 	"fmt"
// )
// type Payment struct{
// 	ID int
// 	UserID int
// 	Amount float64
// 	Status string
// }

// func Validation(p Payment){
// 	if p.Amount<0{
// 		err:=errors.New("Ошибка: количество не может быть меньше или равно нулю ")
// 		fmt.Println(err)
// 	}
// 	validStatuses := []string{"new", "success", "failed"}
// 	isValid := false
// 	for _, s := range validStatuses {
// 		if p.Status == s {
// 			isValid = true
// 			break
// 		}
// 	}
// 	if !isValid{
// 		err2:=errors.New("ошибка: неправильный статус")
// 		fmt.Println(err2)
// 	}
// }

// func ProcessPayment(payments []Payment)(float64, error){
// 	var total float64
// 	for _, value:=range payments{

// 	}
// }

// --------------------------------------Практика 23.04.26_______________________________________________

// Task1
// Проверка дубликата email
// 📌 Структура:
// type User struct {
//  Name  string
//  Email string
// }
// Напиши функцию:
// func IsEmailExists(users []User, email string) bool
// 📌 Нужно:
// вернуть true, если email уже есть
// иначе false
// 📌 Пример:
// email = "test@mail.com"
// → true

// package main

// import (
// 	"fmt"
// 	"strings"
// )
// type User struct{
// 	Name string
// 	Email string
// }

// func ValidationEmail(u User)error{
// 	if strings.Contains(u.Email, "@")!=true{
// 		return fmt.Errorf("Неправильно указан Email")
// 	}
// 	return nil
// }

// func IsEmailExists(users []User, email string)(bool, error){
// 	for _, value:=range users{
// 		if value.Email==email{
// 			return false, nil
// 		}
// 	}
// 	return true, nil
// }

// func main(){
// 	users:=[]User{
// 		{"Suhrob", "hello@gmail.com"},
// 		{"rtyui", "rtyui@tyui.com"},
// 		{"cvbnm", "cvbnm.com"},
// 		{"vbnm", "ertyui.com"},
// 	}
// 	email:="hello@gmail.com"
// 	result, err:=IsEmailExists(users, email)
// 	if err!=nil{
// 		fmt.Println("ошибка")
// 	}else{
// 		fmt.Println(result)
// 	}
// }

// Task3
// Задача 3 — Фильтр + ошибка обработки
// 📌 Условие:
// type Product struct {
//  Name  string
//  Price int
// }
// products := []Product{
//  {"Phone", 100},
//  {"TV", 300},
//  {"Book", 20},
// }
// 📌 Нужно:
// func FilterExpensive(products []Product, minPrice int) ([]Product, error)
// 📌 Логика:
// вернуть продукты дороже minPrice
// если ничего не найдено → вернуть ошибку "no products found"

// package main

// import (
// 	"fmt"
// 	// "errors"
// )
// type Product struct{
// 	Name string
// 	Price int
// }

// func FilterExpensive(products []Product, minPrice int) ([]Product, error){
// 	// if len(products)==0{
// 	// 	return errors.New("ошибка: список не может быть пустым")
// 	// }
// 	// if minPrice<0{
// 	// 	return errors.New("минимальная цена не может быть отрицательной")
// 	// }
// 	for _, value:=range products{
// 		var ProductsMoreThanMinprice []string
// 		if value.Price>minPrice{
// 			ProductsMoreThanMinprice=append(ProductsMoreThanMinprice, value.Name)
// 		}else{
// 			fmt.Println("Таких продуктов не найдено")
// 		}
// 	}
// 	return products, nil
// }
// func main(){
// 	products:=[]Product{
// 		{"Phone", 100},
// 		{"TV", 300},
// 		{"Book", 20},
// 	}
// 	minPrice:=120
// 	result, err:=FilterExpensive(products, minPrice)
// 	if err!=nil{
// 		fmt.Println("ошибка")
// 	}else {
// 		fmt.Println(result)
// 	}
// }

// package main

// import (
// 	"fmt"
// 	"strconv"
// )
// func main(){
// 	var str string
// 	fmt.Scan(&str)
// 	runes:=[]rune(str)
// 	revRunes:=make([]rune, len(runes))
// 	for i:=0; i<len(runes); i++{
// 		revRunes[i]=runes[len(runes)-1-i]
// 	}
// 	res, _:=strconv.Atoi(string(revRunes))
// 	fmt.Println(res)
// }

// __________________________________________ИНтерфейсы__________________________________________

// package main

// import "fmt"

// type Mover interface{
// 	Move() string
// }

// type Car struct{

// }

// type Bird struct{

// }
// func(c Car)Move()string{
// 	return "Едет по дороге"
// }
// func(b Bird)Move()string{
// 	return "Летит в небе"
// }

// func DoMove(m Mover){
// 	fmt.Println(m.Move())
// }

// func main(){
// 	var m Mover
// 	m=Car{}
// 	fmt.Println(m.Move())
// 	m=Bird{}
// 	fmt.Println(m.Move())
// 	c:=Car{}
// 	d:=Bird{}
// 	DoMove(c)
// 	DoMove(d)
// }

// package main

// import (
// 	"fmt"
// )

// func WhatIsThis(i interface{}){
// 	v1,ok:=i.(int)
// 	if ok==true{
// 		fmt.Println("Это целое число", v1)
// 		return
// 	}
// 	v, ok2:=i.(string)
// 	if ok2==true{
// 		fmt.Println("Это строка", v)
// 	}else{
// 		fmt.Println("Неизвестно что внутри")
// 	}
// }
// func main(){
// 	WhatIsThis(10)
// 	WhatIsThis("Hello")
// 	WhatIsThis(true)
// 	WhatIsThis(4567.8)
// }

// package main

// import "fmt"

// type Mover interface{
// 	Move() string
// }

// type Car struct{

// }

// type Bird struct{

// }
// func(c *Car)Move()string{
// 	return "Едет по дороге"
// }
// func(b Bird)Move()string{
// 	return "Летит в небе"
// }

// func DoMove(m Mover){
// 	fmt.Println(m.Move())
// }

// func main(){
// 	var m Mover
// 	m=&Car{}
// 	fmt.Println(m.Move())
// 	m=Bird{}
// 	fmt.Println(m.Move())
// 	c:=&Car{}
// 	d:=Bird{}
// 	DoMove(c)
// 	DoMove(d)
// }

// package main

// import (
// 	"fmt"
// )

// type Printable interface{
// 	Print() string
// }

// type Book struct{
// 	Title string
// }
// type Paper struct{}

// func(b *Book)Print()string{
// 	return "Книга: "+b.Title
// }
// func (p Paper)Print()string{
// 	return "Простой лист бумаги"
// }
// func HandleAnyThing(i interface{}){
// 	v,ok:=i.(Printable)
// 	if ok==true{
// 		fmt.Println(v.Print())
// 		return
// 	}
// 	v1,ok1:=i.(int)
// 	if ok1==true{
// 		fmt.Println("Число:", v1)
// 	}else{
// 		fmt.Println("Неизвестный формат")
// 	}
// }
// func main(){
// 	a:=&Book{
// 		Title: "Преступление и наказание",
// 	}
// 	b:=Paper{}
// 	HandleAnyThing(a)
// 	HandleAnyThing(b)
// 	HandleAnyThing(100)
// 	HandleAnyThing(true)
// }

// ___________________________________Подготовка к экзамену_____________________________________________

// package main

// import "fmt"

// type Reader interface{
// 	Read()string
// }

// type Closer interface{
// 	Close()string
// }

// type EBook interface{
// 	Reader
// 	Closer
// }
// type Kindle struct{
// 	Content string
// }

// func (k Kindle)Read()string{
// 	return k.Content
// }

// func(k Kindle)Close()string{
// 	return "Экран погас"
// }

// func PrepareDevice(e EBook){
// 	fmt.Println("Читаем:",e.Read())
// 	fmt.Println("Cтатус:", e.Close())
// }

// func main(){
// 	myContent:=Kindle{
// 		Content: "цукенгшщз",
// 	}
// 	PrepareDevice(myContent)
// }

// _____________________________________________________________________________________________________________
// package main

// import "fmt"

// type Logger interface{
// 	Log(message string)
// }
// type ConsoleLogger struct{}
// func (c ConsoleLogger)Log(message string){
// 	fmt.Println("[Console]:", message)
// }

// type FileLogger struct{
// 	Filename string
// }
// func (f FileLogger)Log(message string){
// 	fmt.Printf("[File %s ]:%s", f.Filename, message)
// }

// func NotifyAll(loggers []Logger, msg string){
// 	for _, value:=range loggers{
// 		value.Log(msg)
// 	}
// }

// func main(){
// 	list:=[]Logger{
// 		ConsoleLogger{},
// 		FileLogger{Filename: "app.log"},
// 	}
// 	NotifyAll(list, "Система запушена")
// }

// ______________________________________________________________________________________________

// package main

// import "fmt"

// type Payer interface{
// 	Pay(amount int)
// }

// type CreditCard struct{
// 	CardNumber string
// }

// func (c CreditCard)Pay(amount int){
// 	fmt.Printf("Оплачено %d c помощью карты %s\n", amount, c.CardNumber)
// }

// type PayPal struct{
// 	Email string
// }

// func (p PayPal)Pay(amount int){
// 	fmt.Printf("Оплачено %d c через PayPal %s\n", amount,p.Email )
// }

// type Cash struct{}
// func (c Cash)Pay(amount int){
// 	fmt.Printf("Оплачено %d наличными\n", amount)
// }

// func Process(p Payer, amount int){
// 	p.Pay(amount)
// }

// func main(){
// 	Process(CreditCard{"555555555555555555555555"}, 345678)
// 	Process(PayPal{"wertyu@gmail.com"}, 2)
// 	Process(Cash{},2345)
// }

// _______________________________________________________________________

// package main

// import "fmt"

// type Payer interface{
// 	Pay(amount int)
// }

// type CreditCard struct{
// 	CardNumber string
// }

// func (c CreditCard)Pay(amount int){
// 	fmt.Printf("Оплачено %d c помощью карты %s\n", amount, c.CardNumber)
// }

// type PayPal struct{
// 	Email string
// }

// func (p PayPal)Pay(amount int){
// 	fmt.Printf("Оплачено %d c через PayPal %s\n", amount,p.Email )
// }

// type Cash struct{}
// func (c Cash)Pay(amount int){
// 	fmt.Printf("Оплачено %d наличными\n", amount)
// }

// func Process(p Payer, amount int){
// 	p.Pay(amount)
// }

// func main(){
// 	Process(CreditCard{"555555555555555555555555"}, 345678)
// 	Process(PayPal{"wertyu@gmail.com"}, 2)
// 	Process(Cash{},2345)
// }

// ______________________________________________________________________________________________

// package main

// import (
// 	"fmt"
// 	"strings"
// )

// type EmptyError struct{}
// func (e EmptyError)Error() string{
// 	return "Пустая строка-это не допустимо"
// }

// func Check(input string) error{
// 	input=strings.TrimSpace(input)
// 	if input==""{
// 		return EmptyError{}
// 	}
// 	return nil
// }

// func main(){
// 	slice:=[]string{"Привет", "", "Go-сила"}
// 	for _, value:=range slice{
// 		err:=Check(value)
// 		if err!=nil{
// 			fmt.Println(err)
// 		}else{
// 			fmt.Println("Результат:", value)
// 		}
// 	}
// }

// _______________________________________________________________________
// package main

// import "fmt"

// type Car struct{
// 	Model string
// 	Speed int
// }

// func Paint(c *Car, model string){
// 	c.Model=model
// }

// func TurboBoost(c *Car, speed int){
// 	c.Speed+=speed
// }
// func main(){
// 	myCar:=Car{
// 		Model: "BMW",
// 		Speed: 100,
// 	}
// 	fmt.Println(myCar)
// 	Paint(&myCar, "Bugatti")
// 	TurboBoost(&myCar, 200)
// 	fmt.Println(myCar)
// }

// _______________________________________________________________________

// package main

// import "fmt"
// func Swap(a *int, b *int){
// 	var c int
// 	c=*a
// 	*a=*b
// 	*b=c
// }
// func main(){
// 	a:=10
// 	b:=20
// 	fmt.Println(a, b)
// 	Swap(&a, &b)
// 	fmt.Println(a, b)
// }

// _______________________________________________________________________________

// package main

// import "fmt"

// type Messenger interface{
// 	Send(msg string)
// }

// type Email struct{}
// func (e Email)Send(msg string){
// 	fmt.Println("Email:",msg)
// }

// type SMS struct{}
// func (s SMS)Send(msg string){
// 	fmt.Println("SMS:",msg)
// }
// func main(){
// 	contacts:=map[string]Messenger{
// 		"Suhrob":SMS{},
// 		"Ali":Email{},
// 	}

// 	for name, value:=range contacts{
// 		fmt.Println("Для",name)
// 		value.Send("Hello")
// 	}
// }

// package main

// import "fmt"
// func main(){
// 	nums:=[]int{10, -5, 20, -2, 0, -3}

// 	posNeg:=func(nums []int)(int, int){
// 		cntPos:=0
// 		sumNeg:=0
// 		for _, value:=range nums{
// 			if value>0{
// 				cntPos++
// 			}else if value<0{
// 				sumNeg+=value
// 			}
// 		}
// 		return cntPos, sumNeg
// 	}
// 	fmt.Println(posNeg(nums))
// }

// package main

// import "fmt"
// func main(){
// 	newIdGenerator:=func()func()int{
// 		id:=0
// 		return func() int {
// 			id++
// 			return id
// 		}
// 	}
// 	next:=newIdGenerator()
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// 	fmt.Println(next())
// }

// package main

// import (
// 	"fmt"
// 	"strings"
// )

// type Validator interface{
// 	IsValid(value string)bool
// }

// type EmailValidator struct{}
// func (e EmailValidator)IsValid(value string)bool{
// 	if strings.Contains(value, "@")==true{
// 		return true
// 	}
// 	return false
// }

// type LengthValidator struct{}
// func (l LengthValidator)IsValid(value string)bool{
// 	if len(value)>5{
// 		return true
// 	}
// 	return false
// }

// func main(){
// 	check:=[]Validator{
// 		EmailValidator{},
// 		LengthValidator{},
// 	}
// 	test:="go@exam"
// 	for _, value:=range check{
// 		fmt.Println(value.IsValid(test))
// 	}
// }

// package main

// import "fmt"
// func main(){
// 	sales:=[]string{"apple", "banana", "apple", "orange", "banana", "apple"}
// 	counts:=make(map[string]int)
// 	for _, value:=range sales{
// 		counts[value]++
// 	}
// 	fmt.Println(counts)
// }

// __________________________________________Работа  с датой и временем________________________________________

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

// __________________________________________________Практика 8 May 2026________________________________________

// // Task1

// //  Задача 1 — Generic функция поиска
// // Напишите generic функцию:
// // func Contains[T comparable](items []T, value T) bool
// // 📌 Пример:
// Contains([]int{1,2,3}, 2) // true

// Contains([]string{"go", "java"}, "python"
// package main

// import "fmt"

// func Contains[T comparable](items []T, value T)bool{
// 	for _, itemsVal:=range items{
// 		if itemsVal==value{
// 			return true
// 		}
// 	}
// 	return false
// }

// func main(){
// 	fmt.Println(Contains([]int{1, 2, 3}, 2))
// 	fmt.Println(Contains([]string{"go", "java"}, "python"))
// }

// // Task2
// // Generic Min
// // Напишите generic функцию:
// // func Min[T ???](a, b T) T
// // Функция должна возвращать минимальное значение.
// // 📌 Пример:
// // Min(10, 5) // 5

// // Min(3.2, 7.1) // 3.2

// package main

// import "fmt"

// func Min[T int | float64](a, b T) T{
// 	min:=a
// 	if b<a{
// 		min=b
// 	}
// 	return min
// }

// func main(){
// 	fmt.Println(Min(10, 5))
// 	fmt.Println(Min(3.2, 7.1))
// }

// // Task3

// // Чтение оценок из файла

// // Создайте файл:

// // text

// // grades.txt

// // Пример содержимого:

// // text

// // Ali 90
// // Vali 75
// // Sami 40

// // Напишите программу, которая:

// // * читает файл grades.txt
// // * сохраняет данные в map[string]int
// // * выводит только студентов, у которых оценка >= 60

// // 📌 Использовать:

// // * os.Open
// // * bufio.Scanner
// // * strings.Fields
// // * strconv.Atoi

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// 	"strconv"
// )

// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/grades.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()
// 	mappa:=make(map[string]int)
// 	scanner:=bufio.NewScanner(file)

// 	for scanner.Scan(){
// 		line:=scanner.Text()
// 		parts:=strings.Fields(line)
// 		if len(parts)<2{
// 			continue
// 		}
// 		name:=parts[0]
// 		grade, err:=strconv.Atoi(parts[1])
// 		if err != nil {
// 			fmt.Println("Ошибка",err)
// 			continue
// 		}
// 		mappa[name]=grade
// 	}
// 	fmt.Println("Студенты с оценкой >= 60:")
// 	for name, grade := range mappa {
// 		if grade >= 60 {
// 			fmt.Printf("%s: %d\n", name, grade)
// 		}
// 	}
// }

// // Task4

// // Проверка доступа по ролям

// // Создайте структуру:

// // Go

// // type User struct {
// //   Name   string
// //   Role   string
// //   Active bool
// // }

// // Напишите функцию:

// // Go

// // func CanAccess(user User, requiredRole string) error

// // 📌 Условие:

// // * если пользователь неактивен — вернуть ошибку
// // * если роль пользователя не совпадает с requiredRole — вернуть ошибку
// // * если всё нормально — вернуть nil

// // Пример ролей:

// // * "admin"
// // * "manager"
// // * "user"

// package main

// import (
// 	"errors"
// 	"fmt"
// )

// type User struct{
// 	Name string
// 	Role string
// 	Active bool
// }

// func CanAccess(user User, requiredRole string)error{
// 	if user.Active!=true{
// 		err:=errors.New("Ошибка:Пользователь не активен")
// 		return err
// 	}
// 	if user.Role!=requiredRole{
// 		err2:=errors.New("Ошибка:роль польщователя не совпадает")
// 		return err2
// 	}
// 	return nil
// }

// func main(){
// 	user:=User{
// 		Name: "Suhrob",
// 		Role: "admin" ,
// 		Active: true,
// 	}
// 	res:=CanAccess(user, "manager")

// 	fmt.Println(res)
// }

// ____________________________________________Подготовка к экзамену 9 May 2026 _____________________________________________

// package main

// import (
// 	"fmt"
// 	"strings"
// 	"time"
// )

// func main(){
// 	var startTime string
// 	fmt.Println("Введите дату в формате: YYYY-MM-DD")
// 	fmt.Scan(&startTime)
// 	startTime=strings.TrimSpace(startTime)
// 	layout:="2006-01-02"
// 	startTimeParse, _:=time.Parse(layout, startTime)
// 	nowTime:=time.Now()
// 	diff:=nowTime.Sub(startTimeParse)
// 	timePassed:=int(diff.Hours()/24)
// 	if diff<0{
// 		fmt.Printf("До даты %s осталось дней %d", startTime, timePassed*(-1))
// 	}else{
// 		fmt.Printf("С даты %s прошло дней %d", startTime, timePassed)
// 	}
// }

// repeat

// package main

// import (
// 	"fmt"
// 	"strings"
// 	"time"
// )

// func main(){
// 	var start string
// 	fmt.Print("Введите дату в формате YYYY-MM-DD:")
// 	fmt.Scan(&start)
// 	start=strings.TrimSpace(start)
// 	layout:="2006-01-02"
// 	startParse, _:=time.Parse(layout, start)
// 	now:=time.Now()
// 	diff:=now.Sub(startParse)
// 	timePass:=int(diff.Hours()/24)

// 	if diff<0{
// 		fmt.Printf("До даты %s осталось дней %d", start, timePass*(-1))
// 	}else{
// 		fmt.Printf("С даты %s прошло дней %d", start, timePass)
// 	}

// }

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	file, err:=os.Create("WorkWithFiles/files/note.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при создании файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	scanner:=bufio.NewScanner(os.Stdin)
// 	for scanner.Scan(){
// 		text:=scanner.Text()
// 		if text=="exit"{
// 			break
// 		}
// 		_, err:=file.WriteString(text+"\n")
// 		if err!=nil{
// 			fmt.Println("Ошибка при записи:", err)
// 			break
// 		}
// 	}
// 	fmt.Println("Данные сохранены в note.txt")
// 	f, err:=os.ReadFile("WorkWithFiles/files/note.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	fmt.Printf("Содержимое файла note.txt:%s", string(f))
// }

// package main

// import "fmt"

// func SumAny[T int | float64](a []T)float64{
// 	var sumA float64
// 	for _, value:=range a{
// 		sumA+=float64(value)
// 	}
// 	return sumA
// }

// func main(){
// 	ints:=[]int{1, 2, 3}
// 	floats:=[]float64{1.5, 2.5}
// 	fmt.Printf("%.1f\n", SumAny(ints))
// 	fmt.Printf("%f\n", SumAny(floats))
// }

// package main

// import "fmt"

// type Student struct{
// 	Name string
// 	Grades []int
// }

// func(s Student)Average()float64{
// 	if len(s.Grades)==0{
// 		return 0
// 	}
// 	sumGrades:=0
// 	var sumAver float64
// 	lenSlice:=len(s.Grades)
// 	for _, value:=range s.Grades{
// 		sumGrades+=value
// 		sumAver=float64(sumGrades)/float64(lenSlice)
// 	}
// 	return sumAver
// }

// func main(){
// 	students:=make(map[int]Student)
// 	students[1]=Student{
// 		Name: "Suhrob",
// 		Grades: []int{5, 5, 5, 5, 5, 5, 5, 5, 8, 3, 4, 2, 1, 5, 6, 9},
// 	}
// 	students[2]=Student{
// 		Name: "Ali",
// 		Grades: []int{2, 2, 2, 1, 3, 5, 7, 8, 4, 2 , 0, 2 ,1, 3, 6, 7},
// 	}
// 	chek:=func(m map[int]Student){
// 		for id, value:=range m{
// 			fmt.Printf("ID:%d Имя:%s Средняя оценка:%f\n", id, value.Name, value.Average())
// 		}
// 	}
// 	chek(students)
// }

// package main

// import "fmt"

// type Good interface{
// 	GetCategory()string
// }
// type Electronic struct{
// 	Brand string
// }
// func(e Electronic)GetCategory()string{
// 	return "Электроника"
// }

// type Food struct{
// 	IsVegan bool
// }
// func (f Food)GetCategory()string{
// 	return "Еда"
// }

// func CheckProduct(g Good){
// 	switch v:=g.(type){
// 	case Electronic:
// 		fmt.Println(v.Brand)
// 	case Food:
// 		fmt.Println(v.IsVegan)
// 	}
// }

// func main(){
// 	phone:=Electronic{Brand: "iPhone"}
// 	apple:=Food{IsVegan: true}
// 	CheckProduct(phone)
// 	CheckProduct(apple)
// }

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main() {
// 	file, err := os.Open("Exam09May/files/logs.txt")
// 	if err != nil {
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	scanner := bufio.NewScanner(file)
// 	counts := make(map[string]int)

// 	for scanner.Scan() {
// 		line := scanner.Text()
// 		parts := strings.Fields(line)
// 		if len(parts) < 1 {
// 			continue
// 		}
// 		logType := parts[0]
// 		counts[logType]++
// 	}
// 	fmt.Println("Статистика логов:")
// 	for logType, count := range counts {
// 		fmt.Printf("%s: %d\n", logType, count)
// 	}
// 	maxCount := -1
// 	mostFrequent := ""

// 	for logType, count := range counts {
// 		if count > maxCount {
// 			maxCount = count
// 			mostFrequent = logType
// 		}
// 	}

// 	fmt.Println("---")
// 	if mostFrequent != "" {
// 		fmt.Printf("Самый частый тип: %s (%d раз)\n", mostFrequent, maxCount)
// 	}
// }

// __________________________________________________Практика 11 May 2026_______________________________________________

// // Task1

// package main

// import (
// 	"fmt"
// 	"os"
// 	"time"
// )

// type Task struct{
// 	ID int
// 	Title string
// 	Status string
// 	Priority int
// 	AssignedTo string
// 	CreatedAt time.Time
// }
// var tasks []Task

// func addT(id int, title string, status string, priority int, user string){
// 	newTask:=Task{
// 		ID: id,
// 		Title: title,
// 		Status: status,
// 		Priority: priority,
// 		AssignedTo: user,
// 		CreatedAt: time.Now(),
// 	}
// 	tasks = append(tasks, newTask)
// }

// func ShowDone()[]Task{
// 	var done []Task

// 	for _, value:=range	tasks{
// 		if value.Status=="done"{
// 			done = append(done, value)
// 		}
// 	}
// 	return done
// }

// func HigthPrior()Task{
// 	highest:=tasks[0]
// 	for _, value:=range tasks{
// 		if value.Priority>highest.Priority{
// 			highest=value
// 		}
// 	}
// 	return highest
// }

// func MostTaskUser()string{
// 	counts:=make(map[string]int)
// 	for _, value:=range tasks{
// 		counts[value.AssignedTo]++
// 	}
// 	maxTasks:=0 
// 	MostWorker:="Нет сотрудника"
// 	for worker, cnt:=range counts{
// 		if cnt>maxTasks{
// 			maxTasks=cnt
// 			MostWorker=worker
// 		}
// 	}
// 	return MostWorker
// }

// func ShowStats(){
// 	stats:=map[string]int{
// 		"new":0, "in_progress:":0, "done":0,
// 	}
// 	for _, value:=range tasks{
// 		stats[value.Status]++
// 	}
// 	fmt.Printf("Статистика:new:%d in_progress:%d done:%d", stats["new"], stats["in_progress"], stats["done"])
// }

// func saveToFile(nameFile string)error{
// 	file, err:=os.Create("WorkWithFiles/files/tasks.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при создании файла")
// 		return err
// 	}
// 	defer file.Close()
// 	for _, t := range tasks {
// 		line := fmt.Sprintf("ID: %d | Title: %s | Status: %s | Priority: %d | User: %s\n",
// 			t.ID, t.Title, t.Status, t.Priority, t.AssignedTo)
// 		file.WriteString(line)
// 	}
// 	return nil
// }

// func main(){
// 	addT(1, "Сделать задания", "done", 5 , "Сухроб")
// 	addT(2, "qwertyuiop", "in_progress", 8,"Wertyuiop" )
// 	addT(3, "qwerty", "new", 10,"Qwer" )
// 	addT(4, "test", "done", 3,"Ali" )

// 	for _, t := range tasks {
// 		fmt.Printf("[%s] %s (Приоритет: %d) - %s\n", t.Status, t.Title, t.Priority, t.AssignedTo)
// 	}
// 	fmt.Println("_______________________________________________________")
// 	hp := HigthPrior()
// 	fmt.Printf("Самая важная задача: %s (Приоритет: %d)\n", hp.Title, hp.Priority)
// 	fmt.Println("Самый занятый сотрудник:", MostTaskUser())
// 	ShowStats()
// 	err := saveToFile("tasks.txt")
// 	if err != nil {
// 		fmt.Println("\nОшибка сохранения:", err)
// 	} else {
// 		fmt.Println("\nДанные успешно сохранены в tasks.txt")
// 	}
// }
