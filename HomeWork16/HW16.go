// // Task1

// package main

// import(
// 	"errors"
// 	"fmt"
// )

// 	type Delivery interface{
// 		Calculate(weight float64)(float64, error)
// 	}

// 	type CarDelivery struct{}
// 	func(c CarDelivery) Calculate(weight float64) (float64, error){
// 		return weight*10, nil
// 	}

// 	type airDelivery struct{}
// 	func (a airDelivery) Calculate(weight float64) (float64, error){
// 		cost:=weight*25
// 		if cost<100{
// 			err:=errors.New("Минимальная стоимость должна быть 100")
// 			return 0, err
// 		}
// 		return cost, nil
// 	}

// 	type ExpressDelivery struct{}
// 	func(e ExpressDelivery) Calculate(weight float64) (float64, error){
// 		if weight>10{
// 			err:=errors.New("Все не может быть больше 10кг")
// 			return 0, err
// 		}
// 		cost:=weight*40
// 		return cost, nil
// 	}

// 	func CalculateAll(deliveries []Delivery, weight float64)([]float64, []error){
// 		var result []float64
// 		var errs []error

// 		for _, value:=range deliveries{
// 			cost, err:=value.Calculate(weight)
// 			if err!=nil{
// 				errs = append(errs, err)
// 			}else{
// 				result = append(result, cost)
// 			}
// 		}
// 		return result, errs
// 	}

// 	func main(){
// 		types:=[]Delivery{
// 			CarDelivery{},
// 			airDelivery{},
// 			ExpressDelivery{},
// 		}
// 		weight:=12.0

// 		cost,err:=CalculateAll(types, weight)

// 		fmt.Printf("%.2f", cost)

// 		if len(err)>0{
// 			fmt.Println("Ошибки:")
// 			for _, value:=range err{
// 				fmt.Println(value)
// 			}
// 		}
// 	}

// // Task2

// package main
// import (
// 	"bufio"
// 	"errors"
// 	"fmt"
// 	"os"
// 	"strings"
// )
// type Reader interface {
// 	Read(path string) ([]string, error)
// }
// type TxtReader struct{}

// func (t TxtReader) Read(path string) ([]string, error) {
// 	file, err := os.Open(path)
// 	if err != nil {
// 		return nil, errors.New("ошибка при открытии txt файла")
// 	}
// 	defer file.Close()

// 	var lines []string
// 	scanner := bufio.NewScanner(file)
// 	for scanner.Scan() {
// 		lines = append(lines, scanner.Text())
// 	}
// 	return lines, scanner.Err()
// }
// type CSVReader struct{}

// func (c CSVReader) Read(path string) ([]string, error) {
// 	file, err := os.Open(path)
// 	if err != nil {
// 		return nil, errors.New("ошибка при открытии csv файла")
// 	}
// 	defer file.Close()

// 	var allValues []string
// 	scanner := bufio.NewScanner(file)
// 	for scanner.Scan() {
// 		parts := strings.Split(scanner.Text(), ",")
// 		allValues = append(allValues, parts...)
// 	}
// 	return allValues, scanner.Err()
// }
// func ReadAll(readers []Reader, path string) [][]string {
// 	var results [][]string
// 	for _, r := range readers {
// 		data, err := r.Read(path)
// 		if err != nil {
// 			fmt.Printf("Ошибка при чтении %s: %v\n", path, err)
// 			continue
// 		}
// 		results = append(results, data)
// 	}
// 	return results
// }

// func main() {
//     os.WriteFile("test.txt", []byte("Строка 1\nСтрока 2\nСтрока 3"), 0644)
//     os.WriteFile("test.csv", []byte("Имя,Возраст,Город\nSuhrob,25,Dushanbe"), 0644)
//     readers := []Reader{
//         TxtReader{},
//         CSVReader{},
//     }

//     fmt.Println("Чтение TXT:")
//     txtData := ReadAll(readers, "test.txt") 
//     fmt.Println(txtData)

//     fmt.Println("\nЧтение CSV:")
//     csvData := ReadAll(readers, "test.csv")
//     fmt.Println(csvData)
// } 

