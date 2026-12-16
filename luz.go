package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Núcleo do ARA 886 — Iluminação Cênica.
// Plot de luz (planta do palco em SVG), cue list e consumo elétrico
// estimado. Tudo local, só biblioteca padrão.

type Palco struct {
	LarguraM      float64 `json:"largura_m"`
	ProfundidadeM float64 `json:"profundidade_m"`
}

type Refletor struct {
	Nome        string  `json:"nome"`
	Tipo        string  `json:"tipo"` // fresnel, elipsoidal, par, led, moving
	X           float64 `json:"x_m"`  // 0 = esquerda do palco (vista da plateia)
	Y           float64 `json:"y_m"`  // 0 = boca de cena, positivo p/ fundo
	AlturaM     float64 `json:"altura_m"`
	Cor         string  `json:"cor"` // #RRGGBB do gel/filtro
	AnguloGraus float64 `json:"angulo_graus"`
	PotenciaW   float64 `json:"potencia_w"`
	Dimmer      float64 `json:"dimmer"` // 0..1 nível padrão
	FocoX       float64 `json:"foco_x_m"`
	FocoY       float64 `json:"foco_y_m"`
}

type Cue struct {
	Numero  int                `json:"numero"`
	Nome    string             `json:"nome"`
	FadeSeg float64            `json:"fade_s"`
	Niveis  map[string]float64 `json:"niveis"` // nome do refletor -> 0..1
}

type Projeto struct {
	Nome       string     `json:"nome"`
	Palco      Palco      `json:"palco"`
	Refletores []Refletor `json:"refletores"`
	Cues       []Cue      `json:"cues"`
}

func corValida(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for _, r := range c[1:] {
		ok := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
		if !ok {
			return false
		}
	}
	return true
}

func (p Projeto) Validar() error {
	if p.Palco.LarguraM <= 0 || p.Palco.ProfundidadeM <= 0 {
		return fmt.Errorf("palco precisa de largura e profundidade positivas")
	}
	if len(p.Refletores) == 0 {
		return fmt.Errorf("projeto sem refletores")
	}
	nomes := map[string]bool{}
	for _, r := range p.Refletores {
		if r.Nome == "" || nomes[r.Nome] {
			return fmt.Errorf("refletor com nome vazio ou repetido: %q", r.Nome)
		}
		nomes[r.Nome] = true
		if !corValida(r.Cor) {
			return fmt.Errorf("%s: cor %q não é #RRGGBB", r.Nome, r.Cor)
		}
		if r.AnguloGraus <= 0 || r.AnguloGraus >= 180 {
			return fmt.Errorf("%s: ângulo %.1f° fora de (0,180)", r.Nome, r.AnguloGraus)
		}
		if r.PotenciaW < 0 || r.Dimmer < 0 || r.Dimmer > 1 {
			return fmt.Errorf("%s: potência/dimmer inválidos", r.Nome)
		}
		if r.X < -2 || r.X > p.Palco.LarguraM+2 || r.Y < -4 || r.Y > p.Palco.ProfundidadeM+2 {
			return fmt.Errorf("%s: posição (%.1f, %.1f) longe demais do palco", r.Nome, r.X, r.Y)
		}
	}
	for _, c := range p.Cues {
		if c.FadeSeg < 0 {
			return fmt.Errorf("cue %d: fade negativo", c.Numero)
		}
		for nome, nivel := range c.Niveis {
			if !nomes[nome] {
				return fmt.Errorf("cue %d cita refletor desconhecido %q", c.Numero, nome)
			}
			if nivel < 0 || nivel > 1 {
				return fmt.Errorf("cue %d: nível de %s fora de 0..1", c.Numero, nome)
			}
		}
	}
	return nil
}

// ConsumoW estima watts com os dimmers padrão (ou os níveis de uma cue;
// refletor ausente na cue fica em 0).
func (p Projeto) ConsumoW(cue *Cue) float64 {
	total := 0.0
	for _, r := range p.Refletores {
		nivel := r.Dimmer
		if cue != nil {
			nivel = cue.Niveis[r.Nome]
		}
		total += r.PotenciaW * nivel
	}
	return total
}

func (p Projeto) PotenciaInstaladaW() float64 {
	t := 0.0
	for _, r := range p.Refletores {
		t += r.PotenciaW
	}
	return t
}

// RaioDoFeixeM: raio do círculo de luz no piso, da altura e do ângulo.
func RaioDoFeixeM(r Refletor) float64 {
	return r.AlturaM * math.Tan(r.AnguloGraus/2*math.Pi/180)
}

// EnergiaKWh estima o consumo se cada cue durar duracaoMin minutos.
func (p Projeto) EnergiaKWh(duracaoMin float64) float64 {
	kwh := 0.0
	for i := range p.Cues {
		kwh += p.ConsumoW(&p.Cues[i]) / 1000 * duracaoMin / 60
	}
	return kwh
}

type Resumo struct {
	Nome               string  `json:"nome"`
	Refletores         int     `json:"refletores"`
	Cues               int     `json:"cues"`
	PotenciaInstaladaW float64 `json:"potencia_instalada_w"`
	ConsumoPadraoW     float64 `json:"consumo_padrao_w"`
	CueMaisPesada      int     `json:"cue_mais_pesada"`
	ConsumoMaximoW     float64 `json:"consumo_maximo_w"`
	EnergiaShowKWh     float64 `json:"energia_show_kwh"`  // 5 min por cue
	CorrenteMaximaA    float64 `json:"corrente_maxima_a"` // a 220 V
}

func (p Projeto) Resumir() Resumo {
	r := Resumo{Nome: p.Nome, Refletores: len(p.Refletores), Cues: len(p.Cues),
		PotenciaInstaladaW: p.PotenciaInstaladaW(), ConsumoPadraoW: p.ConsumoW(nil),
		EnergiaShowKWh: p.EnergiaKWh(5)}
	for i := range p.Cues {
		if w := p.ConsumoW(&p.Cues[i]); w > r.ConsumoMaximoW {
			r.ConsumoMaximoW, r.CueMaisPesada = w, p.Cues[i].Numero
		}
	}
	r.CorrenteMaximaA = r.ConsumoMaximoW / 220
	return r
}

// CueList devolve a lista de cues em texto de mesa de luz.
func (p Projeto) CueList() string {
	cues := append([]Cue(nil), p.Cues...)
	sort.Slice(cues, func(i, j int) bool { return cues[i].Numero < cues[j].Numero })
	var b strings.Builder
	fmt.Fprintf(&b, "CUE LIST — %s\n", p.Nome)
	for _, c := range cues {
		acesos := []string{}
		for _, r := range p.Refletores {
			if n := c.Niveis[r.Nome]; n > 0 {
				acesos = append(acesos, fmt.Sprintf("%s@%d%%", r.Nome, int(math.Round(n*100))))
			}
		}
		fmt.Fprintf(&b, "Q%-3d %-24s fade %4.1fs · %6.0f W · %s\n",
			c.Numero, c.Nome, c.FadeSeg, p.ConsumoW(&c), strings.Join(acesos, " "))
	}
	return b.String()
}

// PlotSVG desenha a planta do palco: treliça frontal, refletores com
// feixe cônico até o foco e o círculo de luz no piso. Determinístico.
func (p Projeto) PlotSVG(larguraPx int) string {
	margem := 46.0
	escala := (float64(larguraPx) - 2*margem) / p.Palco.LarguraM
	alturaPx := int(p.Palco.ProfundidadeM*escala + 2*margem + 34)
	px := func(x float64) float64 { return margem + x*escala }
	py := func(y float64) float64 { return margem + 20 + y*escala }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larguraPx, alturaPx, larguraPx, alturaPx)
	b.WriteString(`<rect width="100%" height="100%" fill="#101014"/>` + "\n")
	// piso do palco com tábuas
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#2b2118" stroke="#8a6d4a" stroke-width="2"/>`+"\n",
		px(0), py(0), p.Palco.LarguraM*escala, p.Palco.ProfundidadeM*escala)
	for i := 1; i < int(p.Palco.LarguraM); i++ {
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#3a2d1f" stroke-width="1"/>`+"\n", px(float64(i)), py(0), px(float64(i)), py(p.Palco.ProfundidadeM))
	}
	// feixes + círculos no piso
	for _, r := range p.Refletores {
		raio := RaioDoFeixeM(r) * escala
		fmt.Fprintf(&b, `<polygon points="%.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			px(r.X), py(r.Y), px(r.FocoX)-raio*0.7, py(r.FocoY), px(r.FocoX)+raio*0.7, py(r.FocoY), r.Cor, 0.10+0.22*r.Dimmer)
		fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			px(r.FocoX), py(r.FocoY), raio, raio*0.42, r.Cor, 0.16+0.4*r.Dimmer)
	}
	// treliça frontal (linha com X)
	ty := py(-0.6)
	fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#9aa3ad" stroke-width="3"/>`+"\n", px(0), ty, px(p.Palco.LarguraM), ty)
	for x := 0.0; x < p.Palco.LarguraM; x += 0.5 {
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#6b747e" stroke-width="1"/>`+"\n", px(x), ty-7, px(x+0.5), ty+7)
	}
	// refletores
	for _, r := range p.Refletores {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="10" fill="#1c1c22" stroke="%s" stroke-width="3"/>`+"\n", px(r.X), py(r.Y), r.Cor)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`+"\n", px(r.X), py(r.Y), r.Cor)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#e8e4da" font-family="monospace" font-size="11" text-anchor="middle">%s</text>`+"\n", px(r.X), py(r.Y)-15, r.Nome)
	}
	fmt.Fprintf(&b, `<text x="%.1f" y="26" fill="#e8e4da" font-family="monospace" font-size="15">PLOT DE LUZ — %s (planta, boca de cena embaixo)</text>`+"\n", margem, p.Nome)
	fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#9aa3ad" font-family="monospace" font-size="11">palco %.1f × %.1f m · %d refletores · %.0f W instalados</text>`+"\n",
		margem, alturaPx-12, p.Palco.LarguraM, p.Palco.ProfundidadeM, len(p.Refletores), p.PotenciaInstaladaW())
	b.WriteString("</svg>\n")
	return b.String()
}

// GraficoSVG: barras de consumo por cue (gerado pelo próprio código).
func (p Projeto) GraficoSVG() string {
	cues := append([]Cue(nil), p.Cues...)
	sort.Slice(cues, func(i, j int) bool { return cues[i].Numero < cues[j].Numero })
	maxW := 1.0
	for i := range cues {
		maxW = math.Max(maxW, p.ConsumoW(&cues[i]))
	}
	const L, A, base, topo = 820, 460, 400, 70
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", L, A, L, A)
	b.WriteString(`<rect width="100%" height="100%" fill="#101014"/>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="40" fill="#e8e4da" font-family="monospace" font-size="17">Consumo estimado por cue — %s</text>`+"\n", p.Nome)
	larg := 640.0 / math.Max(float64(len(cues)), 1)
	for i := range cues {
		w := p.ConsumoW(&cues[i])
		h := (base - topo) * w / maxW
		x := 90 + float64(i)*larg
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#ffb454"/>`+"\n", x, base-h, larg*0.62, h)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="#e8e4da" font-family="monospace" font-size="12" text-anchor="middle">%.0f W</text>`+"\n", x+larg*0.31, base-h-8, w)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#9aa3ad" font-family="monospace" font-size="12" text-anchor="middle">Q%d %s</text>`+"\n", x+larg*0.31, base+22, cues[i].Numero, cues[i].Nome)
	}
	fmt.Fprintf(&b, `<line x1="70" y1="%d" x2="770" y2="%d" stroke="#6b747e" stroke-width="2"/>`+"\n", base, base)
	fmt.Fprintf(&b, `<text x="40" y="440" fill="#9aa3ad" font-family="monospace" font-size="12">ARA 886 Iluminação Cênica · estimativa potência × dimmer · pico %.0f W (%.1f A a 220 V)</text>`+"\n", maxW, maxW/220)
	b.WriteString("</svg>\n")
	return b.String()
}

func ProjetoDemo() Projeto {
	return Projeto{
		Nome:  "Noite de Estreia (demo)",
		Palco: Palco{LarguraM: 10, ProfundidadeM: 7},
		Refletores: []Refletor{
			{"F1", "fresnel", 1.5, -0.6, 5.5, "#ffd9a0", 36, 1000, 0.8, 2.5, 2.5},
			{"F2", "fresnel", 5.0, -0.6, 5.5, "#fff3e0", 36, 1000, 0.9, 5.0, 3.0},
			{"F3", "fresnel", 8.5, -0.6, 5.5, "#ffd9a0", 36, 1000, 0.8, 7.5, 2.5},
			{"E1", "elipsoidal", 3.0, -0.6, 6.0, "#cfe4ff", 26, 750, 0.6, 4.0, 4.5},
			{"E2", "elipsoidal", 7.0, -0.6, 6.0, "#cfe4ff", 26, 750, 0.6, 6.0, 4.5},
			{"L1", "led", 1.0, 5.5, 4.5, "#ff5a7a", 50, 180, 1.0, 3.0, 3.5},
			{"L2", "led", 9.0, 5.5, 4.5, "#4ab3ff", 50, 180, 1.0, 7.0, 3.5},
			{"P1", "par", 5.0, 6.2, 5.0, "#b48cff", 24, 500, 0.7, 5.0, 2.0},
		},
		Cues: []Cue{
			{1, "Blackout", 0, map[string]float64{}},
			{2, "Abertura quente", 5, map[string]float64{"F1": .8, "F2": .9, "F3": .8}},
			{3, "Diálogo frio", 3, map[string]float64{"E1": .7, "E2": .7, "F2": .3}},
			{4, "Festa", 2, map[string]float64{"L1": 1, "L2": 1, "P1": .8, "F2": .5}},
			{5, "Finale geral", 4, map[string]float64{"F1": 1, "F2": 1, "F3": 1, "E1": .8, "E2": .8, "L1": .6, "L2": .6, "P1": .9}},
		},
	}
}
