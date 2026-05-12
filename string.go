// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"unicode"
// )
// func main(){
// 	text, _ := bufio.NewReader(os.Stdin).ReadString('\n')
// 	textRunes:=[]rune(text)
// 	if unicode.IsUpper(textRunes[0]) && textRunes[len(textRunes)-1] == '.'{
// 		fmt.Println("Right")
// 	}else{
// 		fmt.Println("Wrong")
// 	}
// }

// package main
// import "fmt"
// func IsPalindrome(str []rune, start int, end int) bool {
//     if start >= end {
//         return true
//     }
//     if str[start] != str[end] {
//         return false
//     }
//     return IsPalindrome(str, start+1, end-1)
// }

// func main() {
// 	var text string
// 	fmt.Scan(&text)
//     runes := []rune(text)
//     result := IsPalindrome(runes, 0, len(runes)-1)
//     if result {
//         fmt.Println("Палиндром")
//     } else {
//         fmt.Println("Нет")
//     }
// }

