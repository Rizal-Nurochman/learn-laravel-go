package main

import (
	"fmt"
	"log"

	"github.com/Rizal-Nurochman/learn-laravel-go/internal/savings"
)

func main() {
	var current int64 = 150_000
	var target int64 = 1_000_000
	var targetMonth int64 = 24

	fmt.Println("Vestra - Shared Sharings Tracker")
	fmt.Println("Goal: Buy a Beautiful House")
	fmt.Printf("Target Amount: Rp%v \n", target)
	fmt.Printf("Current Savings: Rp%v \n", current)

	progress, err := savings.Progress(current, target)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Savings progress: %.2v%% \n", progress)

	remaining, err := savings.Remaining(current, target)
	if err != nil {
		log.Fatal(err)
	}

	if current > target {
		fmt.Printf("Your remaining to target: Rp%v \n", 0)
		return
	}

	requiredMonthly, err := savings.RequiredMonthly(current, target, int64(targetMonth))
	if err != nil {
		log.Fatal(err)
	}

	status, err := savings.IsCompleted(current, target)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Completed: %v \n", status)
	fmt.Printf("Remaining months: %v \n", targetMonth)
	fmt.Printf("Your remaining to target: Rp%v \n", remaining)
	fmt.Printf("You must be savings at least: Rp%v per month to target \n", requiredMonthly)
}
