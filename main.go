package main

import (
 "encoding/json"
 "fmt"
 "net/http"
 "os"
)

const agente = "ara1688"
const porta = 16880
const kind = "supercond"
const cor = "#818cf8"
const nome = "Superconductivity Explorer"

var padrao = [3]float64{92, 77, 300}

type entrada struct {
 X float64 `json:"x"`
 Y float64 `json:"y"`
 Z float64 `json:"z"`
}

func resultado(e entrada) map[string]any {
 v, p := compute(kind, e.X, e.Y, e.Z)
 return map[string]any{"agente": agente, "kind": kind, "value": v,
  "parts": []float64{p[0], p[1], p[2]},
  "inputs": map[string]float64{"x": e.X, "y": e.Y, "z": e.Z}, "date": "2026-12-18"}
}
func demo() entrada { return entrada{padrao[0], padrao[1], padrao[2]} }
func printJSON(v any) { b, _ := json.MarshalIndent(v, "", "  "); fmt.Println(string(b)) }

func handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  if r.URL.Path != "/" { http.NotFound(w, r); return }
  w.Header().Set("Content-Type", "text/html; charset=utf-8"); fmt.Fprint(w, paginaHTML)
 })
 mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json")
  fmt.Fprintf(w, "{\"ok\":true,\"agente\":\"%s\",\"porta\":%d}", agente, porta)
 })
 mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(resultado(demo()))
 })
 mux.HandleFunc("/api/calc", func(w http.ResponseWriter, r *http.Request) {
  var e entrada
  if err := json.NewDecoder(r.Body).Decode(&e); err != nil { http.Error(w, "bad json", 400); return }
  w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(resultado(e))
 })
 return mux
}

func main() {
 args := []string{}
 for _, a := range os.Args[1:] { if a != "--lang" { args = append(args, a) } }
 // drop --lang value if present
 limpos := []string{}; skip := false
 for _, a := range os.Args[1:] {
  if skip { skip = false; continue }
  if a == "--lang" { skip = true; continue }
  limpos = append(limpos, a)
 }
 args = limpos
 if len(args) == 0 { fmt.Println("usage: ara1688 demo|calc <file>|grafico [path]|serve|--version"); return }
 switch args[0] {
 case "--version", "version": fmt.Println("ara1688 1.0.0")
 case "demo": printJSON(resultado(demo()))
 case "calc":
  b, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
  var e entrada; if err := json.Unmarshal(b, &e); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
  printJSON(resultado(e))
 case "grafico":
  out := "assets/grafico.svg"; if len(args) > 1 { out = args[1] }
  if err := os.WriteFile(out, []byte(graficoSVG(nome, cor, kind, padrao)), 0644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
  fmt.Println("wrote", out)
 case "serve":
  fmt.Printf("ara1688 at http://127.0.0.1:%d\n", porta)
  if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler()); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
 default: fmt.Fprintln(os.Stderr, "unknown command"); os.Exit(2)
 }
}
