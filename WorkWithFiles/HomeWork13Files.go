// // Task1

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/text.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	scanner:=bufio.NewScanner(file)
// 	count:=0
// 	for scanner.Scan(){
// 		count++
// 	}
// 	fmt.Println("Количество строк:", count)
// }

// // Task2
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/words.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()
// 	scanner:=bufio.NewScanner(file)
// 	scanner.Split(bufio.ScanWords)
// 	count:=0
// 	for scanner.Scan(){
// 		count++
// 	}
// 	fmt.Println("Количество слов:",count)
// }

// // Task3
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	file, err:=os.OpenFile("WorkWithFiles/files/users.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии или создании файла:", err)
// 		return
// 	}
// 	defer file.Close()
// 	scanner:=bufio.NewScanner(os.Stdin)
// 	for scanner.Scan(){
// 		name:=scanner.Text()

// 		if name=="exit"{
// 			break
// 		}

// 		_, err:=file.WriteString(name)
// 		if err!=nil{
// 			fmt.Println("Ошибка ввода:",err)
// 		}
// 	}
// }

// // Task4

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	fmt.Print("Введите слово для поиска:")
// 	inputScanner:=bufio.NewScanner(os.Stdin)
// 	inputScanner.Scan()
// 	target:=inputScanner.Text()

// 	file, err:=os.Open("WorkWithFiles/files/test.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()
// 	fileScanner:=bufio.NewScanner(file)
// 	fileScanner.Split(bufio.ScanWords)
// 	found:=false

// 	for fileScanner.Scan(){
// 		if fileScanner.Text()==target{
// 			found=true
// 			break
// 		}
// 	}
// 	if found==true{
// 		fmt.Println("Найдено")
// 	}else{
// 		fmt.Println("Не найдено")
// 	}
// }

// // Task5
// package main

// import (
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main(){
// 	var login , password string
// 	fmt.Scan(&login)
// 	login=strings.TrimSpace(login)
// 	if login==""{
// 		fmt.Println("Ошибка , имя не может быть пустым")
// 		return
// 	}
// 	fmt.Scan(&password)
// 	password=strings.TrimSpace(password)
// 	if len(password)<6{
// 		fmt.Println("Пароль слишком короткий")
// 		return
// 	}
// 	file, err:=os.OpenFile("WorkWithFiles/files/logs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	_, err=file.WriteString("User registered:"+login+"\n")
// }

// // Task6

// package main

// import (
// 	"fmt"
// 	"io"
// 	"os"
// )

// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/source.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	newFile, err:=os.Create("WorkWithFiles/files/copysource.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при создани файла:", err)
// 		return
// 	}
// 	defer newFile.Close()
// 	copied, err:=io.Copy(newFile, file)
// 	if err!=nil{
// 		fmt.Println("Ошибка при копировании файла:", err)
// 		return
// 	}
// 	fmt.Println("Копирование завершено", copied)
// }

// // Task7
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

// func main(){
// 	fileName:="tasks.txt"
// 	scanner:=bufio.NewScanner(os.Stdin)

// 	for {
// 		fmt.Println("Меню")
// 		fmt.Println("1-Добавить задачу")
// 		fmt.Println("2-Показать задачи")
// 		fmt.Println("0-Выйти")
// 		fmt.Println("Выбирите действие")
// 		scanner.Scan()
// 		choice:=scanner.Text()
// 		switch choice{
// 		case "1":
// 			fmt.Print("Введите описание задачи: ")
// 			scanner.Scan()
// 			task := scanner.Text()
// 			file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 			if err != nil {
// 				fmt.Println("Ошибка открытия файла:", err)
// 				continue
// 			}
// 			file.WriteString(task + "\n")
// 			file.Close()
// 			fmt.Println("Задача сохранена!")

// 		case "2":
// 			fmt.Println("\nВаш список задач:")
// 			file,err := os.Open(fileName)
// 			if err!=nil {
// 				fmt.Println("Список пока пуст.")
// 				continue
// 			}

// 			fileScanner := bufio.NewScanner(file)
// 			for fileScanner.Scan() {
// 				fmt.Println("- " + fileScanner.Text())
// 			}
// 			file.Close()

// 		case "0":
// 			fmt.Println("Выход из программы...")
// 			return
// 		}
// 	}
// }


// // Task8
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strconv"
// )
// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/numbers.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:",err)
// 		return
// 	}
// 	defer file.Close()

// 	scanner:=bufio.NewScanner(file)

// 	var sum int
// 	var max int
// 	var min int

// 	isFirst:=true
// 	for scanner.Scan(){

// 		line:=scanner.Text()
	
// 		num,_:=strconv.Atoi(line)
// 		sum+=num
	
// 		if isFirst {
// 				max = num
// 				min = num
// 				isFirst = false
// 			} else {
// 				if num > max {
// 					max = num
// 				}
// 				if num < min {
// 					min = num
// 				}
// 			}
// 		}
// 		fmt.Printf("Сумма: %d. Максимум: %d. Минимум: %d.\n", sum, max, min)
// }