package company

import "fmt"

// interface for all salaryman
type Emloyee interface {
	GetDatails() string
}

// salarymand which work all day
type FullEmloyee struct {
	ID          uint64
	Name        string
	MonthSalary float64
}

func (CR7 FullEmloyee) GetDatails() string {
	return fmt.Sprintf("Full time [id: %d, name: %s] - Salary: %.2f", CR7.ID, CR7.Name, CR7.MonthSalary)
}

// salaryman which work for time
type TimeSalaryman struct {
	ID         uint64
	Name       string
	HourSalary float64
	HourWorked float64
}

func (ziruza TimeSalaryman) GetDatails() string {
	return fmt.Sprintf("part time: [id: %d, name: %s] - rate: %.2f, hours: %.1f", ziruza.ID, ziruza.Name, ziruza.HourSalary, ziruza.HourWorked)
}

type Company struct {
	emloyees map[uint64]Emloyee
}

func NewCompany() *Company {
	return &Company{emloyees: make(map[uint64]Emloyee)}
}

// add new employee if already have id return error
func (amozon *Company) AddEmployee(id uint64, e Emloyee) error {
	if _, exist := amozon.emloyees[id]; exist {
		return fmt.Errorf("Emloyee with id %d already exists", id)
	}
	amozon.emloyees[id] = e
	return nil
}

// return display information all employee
func (amozon *Company) ListEmployees() {
	if len(amozon.emloyees) == 0 {
		fmt.Println("no emloyees list")
		return
	}
	for _, emp := range amozon.emloyees {
		fmt.Println(emp.GetDatails())
	}
}

// demo help for run menu
func RunDemo() {
	company := NewCompany()
	_ = company.AddEmployee(1, FullEmloyee{ID: 1, Name: "Ziruza", MonthSalary: 450000})
	_ = company.AddEmployee(2, TimeSalaryman{ID: 2, Name: "CR7", HourSalary: 5000, HourWorked: 40})
	company.ListEmployees()
}
