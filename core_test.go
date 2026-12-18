package main

import ("math"; "os"; "strings"; "testing")

func TestDemoValue(t *testing.T) {
 v, p := compute(kind, padrao[0], padrao[1], padrao[2])
 if math.Abs(v-(15)) > math.Abs(15)*1e-9+1e-9 { t.Fatalf("value %v", v) }
 if len(p) != 3 { t.Fatal("parts") }
}
func TestGraficoDeterministic(t *testing.T) {
 a, b := graficoSVG(nome, cor, kind, padrao), graficoSVG(nome, cor, kind, padrao)
 if a != b || !strings.Contains(a, "<svg") { t.Fatal("grafico") }
}
func TestTrilingualPage(t *testing.T) {
 for _, s := range []string{"\"en\"", "\"pt\"", "\"es\"", "data-lang=\"en\"", "data-lang=\"pt\"", "data-lang=\"es\"", "localStorage"} {
  if !strings.Contains(paginaHTML, s) { t.Fatalf("missing %s", s) }
 }
}
func TestReadmes(t *testing.T) {
 for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
  b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
  if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") { t.Fatalf("links %s", f) }
 }
}
