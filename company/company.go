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
	return fmt.Sprintf("[Full-Time] ID: %d, Name: %s, Monthly Salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-Time] ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %.1f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func (c *Company) Run() {
	fmt.Println("\nCompany")
	if len(c.employees) == 0 {
		_ = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 500000})
		_ = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 3500, HoursWorked: 80})
	}
	c.ListEmployees()
}
