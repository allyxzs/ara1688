package main
import ("fmt"; "math"; "strings")
func compute(kind string, x, y, z float64) (float64, [3]float64) {
 switch kind {
 case "carbon": p := [3]float64{x*12*0.42, y*12*0.19, z*250}; return p[0]+p[1]+p[2], p
 case "aqi":
  a := x*50/12; if x > 12 && x <= 35.4 { a = 50+(x-12)*50/23.4 } else if x > 35.4 { a = 100+(x-35.4)*2 }
  b := y*50/54; if y > 54 { b = 50+(y-54)*0.5 }
  c := z*50/54; if z > 54 { c = 50+(z-54) }
  return math.Max(a, math.Max(b, c)), [3]float64{a, b, c}
 case "color":
  cl := func(v float64) float64 { return math.Min(255, math.Max(0, v)) }
  p := [3]float64{0.2126*cl(x), 0.7152*cl(y), 0.0722*cl(z)}; return p[0]+p[1]+p[2], p
 case "laser":
  ph := 1240/math.Max(x, 1); loss := 0.2*z; out := y*math.Pow(10, -loss/10)
  return out, [3]float64{ph, loss, out}
 case "quantum":
  fr := x*z/math.Max(y, 0.001); return fr, [3]float64{fr, 1240/math.Max(x, 1), x/1000}
 case "relativity":
  b := math.Min(math.Max(x, 0), 0.999); g := 1/math.Sqrt(1-b*b)
  return g, [3]float64{g, y*g, z/g}
 case "particle":
  return x/1000, [3]float64{x/1000, x*1.78266192e-30, 1239.84/math.Max(x, 0.001)}
 case "decay":
  f := math.Pow(0.5, z/math.Max(y, 0.001)); return x*f, [3]float64{x*f, x-x*f, f*100}
 case "energy":
  eff := y/100; fi := x*8.2e13*eff/3.6e15; fu := x*3.4e14*eff/3.6e15
  return fu, [3]float64{fi, fu, fu*1000/math.Max(z, 1)}
 default:
  return x-y, [3]float64{x-y, y/math.Max(x, 0.001)*100, y/math.Max(z-y, 1)}
 }
}
func graficoSVG(name, color, kind string, defs [3]float64) string {
 _, p := compute(kind, defs[0], defs[1], defs[2])
 mx := 1e-9; for _, q := range p { mx = math.Max(mx, math.Abs(q)) }
 var b strings.Builder
 fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"280\" viewBox=\"0 0 760 280\"><rect width=\"760\" height=\"280\" rx=\"24\" fill=\"#070b16\"/><text x=\"20\" y=\"42\" font-size=\"26\" font-weight=\"700\" fill=\"#eef2ff\">%s</text>", name)
 for i, q := range p { w := math.Abs(q)/mx*420
  fmt.Fprintf(&b, "<rect x=\"150\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"9\" fill=\"%s\"/><text x=\"20\" y=\"%d\" font-size=\"20\" fill=\"#eef2ff\">%c</text><text x=\"%.1f\" y=\"%d\" font-size=\"18\" fill=\"#aeb9d4\">%.4g</text>", 70+i*56, w, color, 92+i*56, "ABC"[i], 162+w, 92+i*56, q) }
 b.WriteString("</svg>\n"); return b.String()
}
