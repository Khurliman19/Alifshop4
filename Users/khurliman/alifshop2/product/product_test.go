package product

import "fmt"

func ExampleMonthlyPayment() {
	p := Product{
		ID:     1,
		Name:   "Test",
		Price:  2499000,
		Months: 12,
	}
	fmt.Println(MonthlyPayment(p))
	// Output:
	// 208250
	// example test
}
