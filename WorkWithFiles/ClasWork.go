// package main

// import (
//  "bufio"
//  "fmt"
//  "os"
// )

// func main () {
//  file, err := os.Open("WorkWithFiles/files/test.txt")
//  if err != nil {
//   fmt.Println("Ошибка во время открытие файла",err)
//   return
//  }
//  defer file.Close()

//  scanner := bufio.NewScanner(file)

//  var data [] string
//  for scanner.Scan(){
//   data = append(data, scanner.Text())
//  }

//  for i := len(data) - 1; i >= 0; i -- {
//    fmt.Println(data[i])
//  }
// }

// package main

// import (
// 	"fmt"
// 	"io"
// 	"os"
// )
// func main(){
// 	file, err:=os.Open("WorkWithFiles/files/test.txt")
// 	if err!=nil{
// 		fmt.Println("Ошибка открытия файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	anotherFile, err := os.Create("WorkWithFiles/copy_test.txt")
// 		if err != nil {
// 				fmt.Println("Ошибка создания целевого файла:", err)
// 			return
// 		}
// 		defer anotherFile.Close()
// 	Copied, err:=io.Copy(anotherFile,file)
// 	if err != nil {
// 		fmt.Println("Ошибка при копировании:", err)
// 		return
// 	}
// 		fmt.Println("Файл скопирован:", Copied)

// }

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main(){
// 	fileFirst:="WorkWithFiles/files/test.txt"
// 	textForAppend:="qwertyuiopsdfgjklxcvbnm,wertyuiowertyuiop"
// 	file, err := os.OpenFile(fileFirst, os.O_APPEND|os.O_WRONLY, 0644)
// 	if err!=nil{
// 		fmt.Println("Ошибка при открытие файла:", err)
// 		return
// 	}
// 	defer file.Close()

// 	if _, err := file.WriteString(textForAppend); err != nil {
// 		fmt.Printf("Ошибка при записи в файл: %v\n", err)
// 		return
// 	}

// }

