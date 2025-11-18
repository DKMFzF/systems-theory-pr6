package main

import (
	"fmt"
)

const (
	PROJECT_A_INCOME = 70000
	PROJECT_B_INCOME = 50000
	COUNT_DEVELOPERS = 25
)

func main() {
	devTeamOpt()
	srvPerOpt()
	testOpt()
}

func devTeamOpt() {
	fmt.Print("\n\n")
	fmt.Print("TASK 1\n")

	ans := []int{0, 0, 0}

	for x1 := 0; x1 <= COUNT_DEVELOPERS; x1++ {
		for x2 := 0; x2 <= COUNT_DEVELOPERS; x2++ {
			if x1 >= 8 && x1 <= 18 && x2 >= 10 && (x1+x2) <= COUNT_DEVELOPERS {
				income := PROJECT_A_INCOME*x1 + PROJECT_B_INCOME*x2
				if income > ans[2] {
					ans = []int{x1, x2, income}
				}
			}
		}
	}

	fmt.Printf("Max income: %d\n", ans[2])
	fmt.Printf("Devs on project A: %d\n", ans[0])
	fmt.Printf("Devs on project B: %d\n", ans[1])
}

func srvPerOpt() {
	fmt.Print("\n\n")
	fmt.Print("TASK 2\n")

	ans := []int{0, 0, 0, 0, 999999999}

	for x := range 50 {
		for y := range 50 {
			total_requests := 1200*x + 900*y
			total_power := 3*x + 2*y
			total_cost := 60*x + 45*y

			if total_requests >= 9000 && total_power <= 25 {
				if total_cost < ans[4] {
					ans = []int{x, y, total_requests, total_power, total_cost}
				}
			}
		}
	}

	fmt.Printf("Min cost: %d\n", ans[4])
	fmt.Printf("Server type X: %d\n", ans[0])
	fmt.Printf("Server type Y: %d\n", ans[1])
	fmt.Printf("Count RPS: %d\n", ans[2])
	fmt.Printf("Power, kVt: %d\n", ans[3])
}

func testOpt() {
	fmt.Print("\n\n")
	fmt.Print("TASK 3\n")

	ans := []float64{0, 0, 0, 0, 0}

	for x1 := range 41 {
		for x2 := range 41 {
			total_hours := float64(x1 + x2)
			unit_tests := 60 * float64(x1)
			integration_tests := 35 * float64(x2)
			coverage := 0.75*unit_tests + 0.85*integration_tests

			if total_hours <= 50 && unit_tests >= 800 && integration_tests >= 400 {
				if coverage > ans[4] {
					ans = []float64{float64(x1), float64(x2), unit_tests, integration_tests, coverage}
				}
			}
		}
	}

	fmt.Printf("Maximum coverage: %.2f test cases\n", ans[4])
	fmt.Printf("Hours for unit tests: %.0f\n", ans[0])
	fmt.Printf("Hours for integration tests: %.0f\n", ans[1])
	fmt.Printf("Total unit tests: %.0f\n", ans[2])
	fmt.Printf("Total integration tests: %.0f\n", ans[3])
}
