package commands

import (
	"fmt"
	"time"

	"hsebank/internal/domain"
	"hsebank/internal/facade"
)

type Command interface {
	Execute() error
}

type CreateAccountCommand struct {
	F *facade.Facade
	A domain.BankAccount
}

func (c *CreateAccountCommand) Execute() error {
	_, err := c.F.CreateAccount(c.A)
	if err != nil {
		return err
	}
	fmt.Println("Счёт создан")
	return nil
}

type TimedCommand struct {
	Inner Command
	Name  string
}

func (t *TimedCommand) Execute() error {
	start := time.Now()
	err := t.Inner.Execute()
	dur := time.Since(start)
	fmt.Printf("[время выполнения %s: %s]\n", t.Name, dur)
	return err
}
