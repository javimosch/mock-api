package main
import ("encoding/json";"fmt";"log";"net/http";"os";"strconv";"strings")
func main() {
	port := 8080
	specFile := "spec.json"
	if len(os.Args) > 1 { port, _ = strconv.Atoi(os.Args[1]) }
	if len(os.Args) > 2 { specFile = os.Args[2] }
	spec := make(map[string]any)
	if data, err := os.ReadFile(specFile); err == nil {
		json.Unmarshal(data, &spec)
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimRight(r.URL.Path, "/")
		if path == "" { path = "/" }
		if v, ok := spec[path]; ok {
			out, _ := json.MarshalIndent(v, "", "  ")
			w.Write(out)
		} else if v, ok := spec["/"]; ok {
			out, _ := json.MarshalIndent(v, "", "  ")
			w.Write(out)
		} else {
			http.NotFound(w, r)
		}
	})
	fmt.Printf(`{"status":"mock-api","port":%d,"spec":"%s"}`, port, specFile)
	fmt.Println()
	log.Fatal(http.ListenAndServe(":"+strconv.Itoa(port), nil))
}
