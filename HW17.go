// // Task1
// package main

// import (
// 	"errors"
// 	"fmt"
// 	"time"
// 	"os"
// )

// type Book struct{
// 	ID int
// 	Title string
// 	Author string
// 	Pages int
// 	Available bool
// 	CreatedAt time.Time
// }

// type BookManager interface{
// 	AddBook(book Book)error
// 	TakeBook(id int)error
// 	ReturnBook(id int)error
// 	ShowBooks()
// }

// type Library struct{
// 	Books []Book
// }
// func(l *Library)AddBook(book Book)error{
// 	if book.ID<=0{
// 		err:=errors.New("ID книги не может быть меньше или равно нулю")
// 		return err
// 	}
// 	if book.Title==""{
// 		err:=errors.New("Название не может быть пустым")
// 		return err
// 	}
// 	if book.Pages<=0{
// 		err:=errors.New("Страницы должны быть больше нуля")
// 		return err
// 	}
// 	book.Available = true
//     book.CreatedAt = time.Now()
//     l.Books = append(l.Books, book)
// 	return nil
// }

// func (l *Library)TakeBook(id int)error{
// 	for i , b:=range l.Books{
// 		if b.ID==id{
// 			if b.Available==false{
// 				err:=errors.New("Книга уже занята")
// 				return err
// 			}
// 			l.Books[i].Available=false
// 			return nil
// 		}
// 	}
// 	err:=errors.New("Книга не найдена")
// 	return err
// }

// func(l *Library)ReturnBook(id int)error{
// 	for i, value:=range l.Books{
// 		if value.ID==id{
// 			if value.Available==true{
// 				return errors.New("Книга уже свободна")
// 			}
// 			l.Books[i].Available=true
// 			return nil
// 		}
// 	}
// 	return errors.New("Книга не найдена")
// }

// func(l *Library)ShowBooks(){
// 	fmt.Println("Все книги")
// 	for _, value:=range l.Books{
// 		status:="Свободна"
// 		if value.Available==false{
// 			status="Занята"
// 		}
// 		fmt.Printf("%d : %s %s %d стр %s\n", value.ID, value.Title, value.Author, value.Pages, status)
// 	}
// }

// func(l *Library)FindMAxPages(){
// 	if len(l.Books)==0{
// 		return
// 	}
// 	maxPag:=l.Books[0]
// 	for _, value:=range l.Books{
// 		if value.Pages>maxPag.Pages{
// 			maxPag=value
// 		}
// 	}
// 	fmt.Printf("Книга с самым большим количетвом строниц:%s, %dстр", maxPag.Title, maxPag.Pages )
// }

// func(l *Library)TopAuthor(){
// 	counts:=make(map[string]int)
// 	for _, value:=range l.Books{
// 		counts[value.Author]++
// 	}
// 	maxBooks:=0
// 	topAuthor:=""
// 	for author, count:=range counts{
// 		if count>maxBooks{
// 			maxBooks=count
// 			topAuthor=author
// 		}
// 	}
// 	fmt.Printf("Автор с наибольшем количеством книг:%s %d штук", topAuthor, maxBooks)
// }

// func(l *Library)ShowStatFreeBisy(){
// 	free:=0
// 	bisy:=0
// 	for _, value:=range l.Books{
// 		if value.Available==true{
// 			free++
// 		}else{
// 			bisy++
// 		}
// 	}
// 	fmt.Printf("Свободно: %d Занято: %d", free, bisy)
// }

// func(l *Library)SaveToFile(nameFile string)error{
// 	content := "ID | Title | Author | Pages | Available\n"
// 	for _, b := range l.Books {
// 		content += fmt.Sprintf("%d | %s | %s | %d | %t\n", b.ID, b.Title, b.Author, b.Pages, b.Available)
// 	}
// 	return os.WriteFile(nameFile, []byte(content), 0644)
// }

// func main(){
// 	lib := &Library{}
// 	lib.AddBook(Book{ID: 1, Title: "Мастер и Маргарита", Author: "Булгаков", Pages: 448})
// 	lib.AddBook(Book{ID: 2, Title: "1984", Author: "Оруэлл", Pages: 328})
// 	lib.AddBook(Book{ID: 3, Title: "Скотный двор", Author: "Оруэлл", Pages: 120})
// 	lib.AddBook(Book{ID: 4, Title: "Преступление и наказание", Author: "Михаил Достоевский", Pages: 559})
// 	lib.TakeBook(1)
// 	lib.ShowBooks()
// 	lib.FindMAxPages()
// 	lib.TopAuthor()
// 	lib.SaveToFile("WorkWithFiles/files/library.txt")
// 	err := lib.SaveToFile("library.txt")
// 	if err != nil {
// 		fmt.Println("Ошибка сохранения:", err)
// 	} else {
// 		fmt.Println("\nБиблиотека сохранена в library.txt")
// 	}
// }

// // Task2
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strconv"
// 	"strings"
// )

// type Order struct{
// 	User string
// 	Product string
// 	Price float64
// 	Status string
// }

// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/order.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла")
// 		return
// 	}
// 	defer file.Close()
// 	var orders []Order
// 	scanner:=bufio.NewScanner(file)
// 	for scanner.Scan(){
// 		line:=scanner.Text()
// 		parts:=strings.Fields(line)
// 		if len(parts)<4{
// 			continue
// 		}
// 		price, _:=strconv.ParseFloat(parts[2], 64)
// 		orders = append(orders, Order{
// 			User: parts[0],
// 			Product: parts[1],
// 			Price: price,
// 			Status: parts[3],
// 		})
// 	}
// 	successCnt:=0
// 	failedCnt:=0
// 	totalSuccess:=0.0

// 	userOrders := make(map[string]int)
// 	userSpending := make(map[string]float64)
// 	productCount := make(map[string]int)

// 	for _, value:=range orders{
// 		if value.Status=="success"{
// 			successCnt++
// 			totalSuccess+=value.Price
// 			userSpending[value.User]+=value.Price
// 		}else{
// 			failedCnt++
// 		}
// 		userOrders[value.User]++
// 		productCount[value.Product]++
// 	}
// 	topUser := ""
// 	maxOrders := 0
// 	for user, count := range userOrders {
// 		if count>maxOrders {
// 			maxOrders=count
// 			topUser=user
// 		}
// 	}

// 	popularProduct := ""
// 	maxProdSales := 0
// 	for prod, count := range productCount {
// 		if count > maxProdSales {
// 			maxProdSales = count
// 			popularProduct = prod
// 		}
// 	}

// 	fmt.Printf("Успешных: %d, Неуспешных: %d\n", successCnt, failedCnt)
// 	fmt.Printf("Общая сумма успешных: %.2f\n", totalSuccess)
// 	fmt.Printf("Самый активный покупатель: %s:%d заказов\n", topUser, maxOrders)
// 	fmt.Printf("Самый популярный товар: %s\n", popularProduct)

// }