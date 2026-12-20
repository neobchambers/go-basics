package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readCompanyLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func Run(reader *bufio.Reader) {
	c := NewCompany()

	for {
		fmt.Println("Company")
		fmt.Println("1. Add full-time employee")
		fmt.Println("2. Add part-time employee")
		fmt.Println("3. List employees")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, err := strconv.Atoi(readCompanyLine(reader))
		if err != nil {
			fmt.Println("Invalid choice")
			continue
		}

		switch choice {
		case 1:
			fmt.Print("ID: ")
			id, err := strconv.ParseUint(readCompanyLine(reader), 10, 64)
			if err != nil {
				fmt.Println("Invalid ID")
				continue
			}

			fmt.Print("Name: ")
			name := readCompanyLine(reader)

			fmt.Print("Monthly salary: ")
			salary, err := strconv.ParseFloat(readCompanyLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid salary")
				continue
			}

			err = c.AddEmployee(id, FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case 2:
			fmt.Print("ID: ")
			id, err := strconv.ParseUint(readCompanyLine(reader), 10, 64)
			if err != nil {
				fmt.Println("Invalid ID")
				continue
			}

			fmt.Print("Name: ")
			name := readCompanyLine(reader)

			fmt.Print("Hourly rate: ")
			rate, err := strconv.ParseFloat(readCompanyLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid hourly rate")
				continue
			}

			fmt.Print("Hours worked: ")
			hours, err := strconv.ParseFloat(readCompanyLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid hours")
				continue
			}

			err = c.AddEmployee(id, PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case 3:
			c.ListEmployees()

		case 0:
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
