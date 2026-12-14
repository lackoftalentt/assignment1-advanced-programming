package company

import (
	"strings"
	"testing"
)

func TestCompanyAddEmployeeAndDetails(t *testing.T) {
	c := NewCompany()

	ft := FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 450000}
	pt := PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 3500, HoursWorked: 20}

	if err := c.AddEmployee(ft.ID, ft); err != nil {
		t.Fatalf("expected nil error adding full-time employee, got %v", err)
	}
	if err := c.AddEmployee(pt.ID, pt); err != nil {
		t.Fatalf("expected nil error adding part-time employee, got %v", err)
	}

	// Duplicate ID must return an error.
	if err := c.AddEmployee(1, ft); err == nil {
		t.Fatalf("expected error adding duplicate employee ID 1, got nil")
	}

	// Nil employee must return an error.
	if err := c.AddEmployee(3, nil); err == nil {
		t.Fatalf("expected error adding nil employee, got nil")
	}

	if len(c.Employees) != 2 {
		t.Fatalf("expected 2 employees in company, got %d", len(c.Employees))
	}

	if got := c.Employees[1].GetDetails(); !strings.Contains(got, "Full-Time") || !strings.Contains(got, "450000.00") {
		t.Errorf("unexpected full-time details: %s", got)
	}
	if got := c.Employees[2].GetDetails(); !strings.Contains(got, "Part-Time") || !strings.Contains(got, "70000.00") {
		t.Errorf("unexpected part-time details: %s", got)
	}
}
