// // Task1
// package main
// import "fmt"
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	if len(text)==0{
// 		fmt.Println("empty")
// 		return
// 	}
// 	runes:=[]rune(text)
// 	fmt.Printf("%c, %c", runes[0], runes[len(runes)-1])
// }

// // Task2
// package main
// import (
// 	"fmt"
// 	"strings"
// )
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	lowerText:=strings.ToLower(text)
// 	result:=strings.Count(lowerText, "go")
// 	fmt.Println(result)
// }

// // Task3
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// )
// func main(){
// 	reader:=bufio.NewReader(os.Stdin)
// 	text, _ :=reader.ReadString('\n')
// 	text=strings.TrimSpace(text)
// 	result:=strings.ReplaceAll(text," ", "")
// 	fmt.Println(result)
// }

// // Task5
// package main

// import "fmt"
// func main(){
// 	var text string
// 	fmt.Scan(&text)
// 	bytes:=[]byte(text)
// 	IsPalindrome:=true
// 	n:=len(bytes)
// 	for i:=1 ; i<n/2 ; i++{
// 		if bytes[i]!=bytes[n-1-i]{
// 			IsPalindrome=false
// 			break
// 		}
// 	}
// 	if IsPalindrome{
// 		fmt.Println("YES")
// 	}else{
// 		fmt.Println("NO")
// 	}
// }

// // Task6
// package main

// import "fmt"
// func main(){
// 	var n int
// 	fmt.Scan(&n)
// 	var longestWord string
// 	var maxLengh int
// 	for i:=0; i<n ;i++{
// 		var currentWord string
// 		fmt.Scan(&currentWord)
// 		currentRunes:=[]rune(currentWord)
// 		currentLength:=len(currentRunes)
// 		if currentLength>maxLengh{
// 			maxLengh=currentLength
// 			longestWord=currentWord
// 		}
// 	}
// 	fmt.Println(longestWord)
// }

// // Task7
// package main

// import (
// 	"fmt"
// )

// func isUnique(s string) bool {
// 	runes := []rune(s)
// 	for i := 0; i < len(runes); i++ {
// 		for j := i + 1; j < len(runes); j++ {
// 			if runes[i] == runes[j] {
// 				return false
// 			}
// 		}
// 	}
// 	return true
// }

// func main() {
// 	var input string
// 	fmt.Scanln(&input)

// 	if isUnique(input) {
// 		fmt.Println("YES")
// 	} else {
// 		fmt.Println("NO")
// 	}
// }