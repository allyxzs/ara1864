package main

import ("math"; "sort")

type Item struct {
	Name string `json:"name"`; Place string `json:"place"`; Kind string `json:"kind"`
	Value float64 `json:"value"`; Aux float64 `json:"aux"`; Year int `json:"year"`
	SharePct float64 `json:"share_pct,omitempty"`
}
type Summary struct {
	Count int `json:"count"`; Total float64 `json:"total"`; Mean float64 `json:"mean"`
	TopName string `json:"top_name"`; TopValue float64 `json:"top_value"`
	Insight float64 `json:"insight"`; Kinds map[string]int `json:"kinds"`
}
type Report struct {
	Agent string `json:"agent"`; Name string `json:"name"`; Port int `json:"port"`
	Items []Item `json:"items"`; Summary Summary `json:"summary"`
}
var kindKeys = []string{"bridge","tunnel"}
var dataset = []Item{
	{Name: "Danyang–Kunshan Grand Bridge", Place: "China", Kind: "bridge", Value: 164.8, Aux: 2, Year: 2011},
	{Name: "Gotthard Base Tunnel", Place: "Switzerland", Kind: "tunnel", Value: 57.1, Aux: 2, Year: 2016},
	{Name: "Seikan Tunnel", Place: "Japan", Kind: "tunnel", Value: 53.85, Aux: 2, Year: 1988},
	{Name: "Channel Tunnel", Place: "United Kingdom / France", Kind: "tunnel", Value: 50.45, Aux: 2, Year: 1994},
	{Name: "Lærdal Tunnel", Place: "Norway", Kind: "tunnel", Value: 24.5, Aux: 2, Year: 2000},
	{Name: "Vasco da Gama Bridge", Place: "Portugal", Kind: "bridge", Value: 17.2, Aux: 6, Year: 1998},
	{Name: "Øresund Bridge", Place: "Denmark / Sweden", Kind: "bridge", Value: 7.85, Aux: 4, Year: 2000},
	{Name: "Akashi Kaikyo Bridge", Place: "Japan", Kind: "bridge", Value: 3.91, Aux: 6, Year: 1998},
	{Name: "Golden Gate Bridge", Place: "United States", Kind: "bridge", Value: 2.74, Aux: 6, Year: 1937},
	{Name: "Millau Viaduct", Place: "France", Kind: "bridge", Value: 2.46, Aux: 4, Year: 2004},
}
func round2(v float64) float64 { return math.Round(v*100) / 100 }
func insight(items []Item) float64 {
	if len(items) == 0 { return 0 }
	br, tu := 0.0, 0.0
	for _, i := range items {
		if i.Kind == "bridge" && i.Value > br { br = i.Value }
		if i.Kind == "tunnel" && i.Value > tu { tu = i.Value }
	}
	if br == 0 { return 0 }
	return round2(tu / br)
}
func analyze(items []Item, threshold float64, kind string) Report {
	out := []Item{}
	for _, i := range items {
		if i.Value >= threshold && (kind == "" || kind == "all" || i.Kind == kind) { out = append(out, i) }
	}
	sort.Slice(out, func(x, y int) bool { return out[x].Value > out[y].Value })
	total := 0.0; kinds := map[string]int{}
	for _, k := range kindKeys { kinds[k] = 0 }
	for _, i := range out { total += i.Value; kinds[i.Kind]++ }
	for x := range out { if total > 0 { out[x].SharePct = round2(100 * out[x].Value / total) } }
	s := Summary{Count: len(out), Total: round2(total), Insight: insight(items), Kinds: kinds}
	if len(out) > 0 { s.Mean = round2(total / float64(len(out))); s.TopName = out[0].Name; s.TopValue = out[0].Value }
	return Report{Agent: "ara1864", Name: "Bridges and Tunnels Explorer", Port: 18640, Items: out, Summary: s}
}
func demo() Report { return analyze(dataset, 0, "all") }
