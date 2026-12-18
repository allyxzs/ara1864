package main

import ("encoding/json"; "fmt"; "net/http")
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8"); fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1864","porta":18640}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(demo())
	})
	post := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in struct { Threshold float64 `json:"threshold"`; Kind string `json:"kind"` }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w, "bad json", 400); return }
		w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(analyze(dataset, in.Threshold, in.Kind))
	}
	mux.HandleFunc("/api/explore", post)
	return mux
}
func serve() {
	addr := "127.0.0.1:18640"
	fmt.Println("ARA 1864 Bridges and Tunnels Explorer at http://" + addr)
	if err := http.ListenAndServe(addr, handler()); err != nil { panic(err) }
}
