package company

import "fmt"

// Employee defines the common behavior for all employee types in a company.
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee represents a salaried employee paid monthly.
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

// GetDetails returns a formatted summary of the full-time employee.
func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time | ID: %d | Name: %s | Monthly Salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

// PartTimeEmployee represents an hourly employee paid by hours worked.
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails returns a formatted summary of the part-time employee.
func (e PartTimeEmployee) GetDetails() string {
	totalPay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf(
		"Part-Time | ID: %d | Name: %s | Hourly Rate: %.2f | Hours: %.1f | Total Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, totalPay,
	)
}

// Company stores employees of different types indexed by unique employee ID.
type Company struct {
	Employees map[uint64]Employee
}

// NewCompany creates and initializes an empty Company.
func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee to the company under the given ID.
// It returns an error if the employee is nil or if the ID already exists.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if e == nil {
		return fmt.Errorf("employee cannot be nil")
	}
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee stored in the company.
func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}
	for _, emp := range c.Employees {
		fmt.Println(emp.GetDetails())
	}
}
