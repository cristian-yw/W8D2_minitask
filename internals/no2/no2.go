package no2

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phone string) Person {
	return Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p Person) Print() string {
	return fmt.Sprintf("Name: %s, Address: %s, Phone: %s", p.Name, p.Address, p.Phone)
}

func (p Person) Greet() {
	fmt.Printf("Halo %s\n", p.Name)
}
func (p *Person) SetName(newname string) {
	p.Name = newname
}
