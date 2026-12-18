package main

import (
	"fmt"
	"math"
)

type Input struct {
	VoltageV float64 `json:"voltage_v"`
	R1Ohm    float64 `json:"r1_ohm"`
	R2Ohm    float64 `json:"r2_ohm"`
	R3Ohm    float64 `json:"r3_ohm"`
}
type Result struct {
	SeriesReqOhm      float64 `json:"series_req_ohm"`
	SeriesCurrentA    float64 `json:"series_current_a"`
	ParallelReqOhm    float64 `json:"parallel_req_ohm"`
	ParallelCurrentA  float64 `json:"parallel_current_a"`
	ParallelPowerW    float64 `json:"parallel_power_w"`
}

func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

func compute(in Input) (Result, error) {
	if in.VoltageV <= 0 || in.R1Ohm <= 0 || in.R2Ohm <= 0 || in.R3Ohm <= 0 {
		return Result{}, fmt.Errorf("voltage and resistances must be positive")
	}
	series := in.R1Ohm + in.R2Ohm + in.R3Ohm
	parallel := 1 / (1/in.R1Ohm + 1/in.R2Ohm + 1/in.R3Ohm)
	return Result{round4(series), round4(in.VoltageV / series), round4(parallel),
		round4(in.VoltageV / parallel), round4(in.VoltageV * in.VoltageV / parallel)}, nil
}

func demoInput() Input { return Input{12, 100, 220, 470} }
