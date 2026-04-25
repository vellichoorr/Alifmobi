package card

import "fmt"

func ExampleTopUp() {
	c := Card{ID: 1, PAN: "UZCARD**0000", Balance: 10000, Active: true}
	c.Balance += 5000
	fmt.Println(c.Balance)
	// Output: 15000
}
