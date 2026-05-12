// // Task2

// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main(){
// 	file, err:=os.Open("Exam09May/files/logs.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытии файла:", err)
// 		return
// 	}
// 	defer file.Close()
// 	scanner:=bufio.NewScanner(file)
// 	data:=make(map[string]int)
// 	for scanner.Scan(){
// 		line:=scanner.Text()
// 		parts:=strings.Fields(line)
// 		if len(parts)<2{
// 			continue
// 		}
// 		typeLoges:=parts[0]
// 		// typeInfo:=parts[1]
// 		data[typeLoges]++
// 		// for _, value:=range typeLoges{
// 		// }
// 	}
// 	fmt.Println(data)
// 	if data["ERROR"]>data["INFO"] && data["ERROR"]> data["WARNING"]{
// 		fmt.Println(data["ERROR"])
// 	}
// 	if data["INFO"]>data["ERROR"] && data["INFO"] > data["WARNING"]{
// 		fmt.Println(data["INFO"])
// 	}
// 	if data["WARNING"] > data["ERROR"] && data["WARNING"] > data["INFO"]{
// 		fmt.Println(data["WARNING"])
// 	}
// }

