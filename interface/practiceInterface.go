// // Пример
// package main

// import (
//  "errors"
//  "fmt"
// )


// type PaymentMethod interface {
//  Pay(amount float64) error
// }

// //----------------- CARD ----------------------------//

// type Card struct {
//  Number string
//  Balance float64
// }

// var ErrWrongAmount = errors.New("сумма должна быть положительным")

// func (c *Card) Pay(amount float64) error {
//  if amount <= 0 {
//   return ErrWrongAmount
//  }

//  if c.Balance < amount {
//   return errors.New("недастаточно суммы в карте")
//  }

//  c.Balance -= amount
//  fmt.Println("оплаты была с карты на сумму",amount)

//  return nil
// }

// //----------------- WALLET ----------------------------//

// type Wallet struct {
//  ID string
//  Balance float64
// }

// func (w *Wallet) Pay(amount float64) error {
//  if amount <= 0 {
//   return ErrWrongAmount
//  }

//  if w.Balance < amount {
//   return errors.New("недастаточно суммы в кошельке")
//  }

//  w.Balance -= amount
//  fmt.Println("оплаты была с кошелька на сумму",amount)
//  return nil
// }


// //----------------Process--------------------------//

// func ProcessPayment(p PaymentMethod,amount float64) {
//  err := p.Pay(amount)
//  if err != nil {
//   fmt.Println("Ошибка оплаты:",err)
//   return
//  }

//  fmt.Println("Успешная оплата")
// }



// func main() {
//  card := &Card {
//   Number: "5555009031292",
//   Balance: 100,
//  }

//  wallet := &Wallet{
//   ID: "user-1",
//   Balance: 50,
//  }

//  ProcessPayment(card,30)
//  ProcessPayment(wallet,60)
//  ProcessPayment(wallet,20)

//  fmt.Println("Остаток баланса карты:",card.Balance)
//  fmt.Println("Остаток баланса кошелька:", wallet.Balance)
// }



// ______________________________________________01.05.2026___________________________________________________


package main

type Storage struct{
	data map[string]interface{}
}

func (s *Storage)Set(key string, value interface{}){
	s.data[key]=value
}
func (s *Storage)Get(key string)(interface{}, bool){
	
}