package main

import (
	"fmt"
)

type Input struct {
	Base    int64 `json:"base"`
	Cap     int64 `json:"cap"`
	Budget  int64 `json:"budget"`
	Retries int   `json:"retries"`
}

// Delays plans exponential retry delays under a total waiting budget.
func Delays(in Input) ([]int64, error) {
	var zero []int64
	if in.Base < 1 || in.Cap < in.Base || in.Budget < 0 || in.Retries < 0 || in.Retries > 10000 {
		return zero, fmt.Errorf("invalid backoff parameters")
	}
	out := []int64{}
	delay := in.Base
	for i := 0; i < in.Retries && delay <= in.Budget; i++ {
		out = append(out, delay)
		in.Budget -= delay
		if delay > in.Cap/2 {
			delay = in.Cap
		} else {
			delay *= 2
		}
	}
	return out, nil
}
