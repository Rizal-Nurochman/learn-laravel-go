package main

import (
	"fmt"
	"log"

	"github.com/Rizal-Nurochman/learn-laravel-go/internal/savings"
)

func main() {
	var current int64 = 150_000
	var target int64 = 1_000_000

	progress, err := savings.Progress(current, target)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Savings progress: %.2v%% \n", progress)
}
