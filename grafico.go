package main

import "fmt"

func graficoSVG() string {
	r, _ := compute(demoInput())
	vals := []struct{ k string; v float64 }{{"series_req_ohm", r.SeriesReqOhm}, {"series_current_a", r.SeriesCurrentA}, {"parallel_req_ohm", r.ParallelReqOhm}, {"parallel_current_a", r.ParallelCurrentA}, {"parallel_power_w", r.ParallelPowerW}}
	mx := 0.0
	for _, x := range vals { if x.v > mx { mx = x.v } }
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"980\" height=\"%d\" viewBox=\"0 0 980 %d\">\n<rect width=\"100%%\" height=\"100%%\" fill=\"#070b14\"/>\n<text x=\"30\" y=\"42\" fill=\"#fff\" font-size=\"26\" font-family=\"sans-serif\">ARA 1608 · Electric Circuits Lab — demo</text>\n", 110+len(vals)*52, 110+len(vals)*52)
	for i, x := range vals {
		w := x.v / mx * 560
		if w < 8 { w = 8 }
		col := "#e879f9"
		if i%2 == 1 { col = "#38bdf8" }
		y := 70 + i*52
		s += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#dbeafe\" font-size=\"15\">%s</text><rect x=\"300\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"8\" fill=\"%s\"/><text x=\"%.1f\" y=\"%d\" fill=\"#fff\" font-size=\"15\">%g</text>\n", y+20, x.k, y, w, col, 310+w, y+20, x.v)
	}
	return s + "</svg>\n"
}
