package card

import "fmt"

type Card struct {
	ID      int
	PAN     string
	Balance int
	Active  bool
}

func TopUp(c *Card, amount int) {
	if !c.Active {
		fmt.Println("Пополнение запрещено")
		return
	}
	c.Balance += amount
	fmt.Printf("Пополнение: +%d сум\n", amount)
	fmt.Printf("Баланс: %d сум\n", c.Balance)
}

func Block(c *Card) {
	c.Active = false
	fmt.Println("Карта заблокирована")
}

func PrintCard(c Card) {
	status := "активно"
	if !c.Active {
		status = "заблокирована"
	}
	fmt.Println("====== Alif Card ======")
	fmt.Printf("ID: %d\n", c.ID)
	fmt.Printf("PAN: %s\n", c.PAN)
	fmt.Printf("Баланс: %d сум\n", c.Balance)
	fmt.Printf("Статус: %s\n", status)
	fmt.Println("=======================")
}
