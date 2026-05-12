// // Task1
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	var tim string
// 	fmt.Scan(&tim)
// 	data, _:=time.Parse(time.RFC3339, tim)
// 	unixDate:=data.Format("Mon Jan _2 15:04:05 MST 2006")
// 	fmt.Println(unixDate)
// }

// // Task2
// package main

// import (
//     "fmt"
//     "bufio"
//     "os"
//     "time"
// )

// func main() {
//     n := bufio.NewReader(os.Stdin)
//     inputTime,_ := n.ReadString('\n')
//     inputTime = inputTime[:len(inputTime)-1]

//     parsedTimes,err := time.Parse(time.DateTime,inputTime)
//     if err != nil {
//         fmt.Println(err)
//         return
//     }

//     if parsedTimes.Hour() >= 13 {
//         parsedTimes = parsedTimes.AddDate(0,0,1)
//         fmt.Println(parsedTimes.Format(time.DateTime))
//     }else {
//         fmt.Println(parsedTimes.Format(time.DateTime))
//     }
// }

// // Task3
// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"strings"
// 	"time"
// )

// func main(){
// 	str, err:=bufio.NewReader(os.Stdin).ReadString('\n')
// 	if err!=nil{
// 		return
// 	}
// 	s1, s2 := strings.Split(str, ",")[0], strings.Split(str, ",")[1]
// 	firsParse, _:=time.Parse("02.01.2006 15:04:05", s1)
// 	secondParse, _:=time.Parse("02.01.2006 15:04:05", s2)
// 	diff:=firsParse.Sub(secondParse)
// 	if diff.Hours() < 0 {
// 		fmt.Println()
// 	}
// 	fmt.Println(diff.Hours())
// }

