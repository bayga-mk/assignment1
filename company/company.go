package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | Name: %s | Full-time | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | Name: %s | Part-time | Hourly rate: %.2f | Hours worked: %.2f | Total pay: %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()
	fullTime := FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 3000}
	partTime := PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 20, HoursWorked: 80}

	if err := company.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
	}
	if err := company.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n=== Company ===")
	company.ListEmployees()
}
