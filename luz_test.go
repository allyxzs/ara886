package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoValidaEResumo(t *testing.T) {
	p := ProjetoDemo()
	if err := p.Validar(); err != nil {
		t.Fatal(err)
	}
	r := p.Resumir()
	if r.Refletores != 8 || r.Cues != 5 || r.PotenciaInstaladaW != 5360 {
		t.Fatalf("resumo inesperado: %+v", r)
	}
	if r.CueMaisPesada != 5 || math.Abs(r.ConsumoMaximoW-4866) > 0.01 {
		t.Fatalf("cue mais pesada: %+v", r)
	}
	if math.Abs(r.CorrenteMaximaA-4866.0/220) > 0.01 {
		t.Fatalf("corrente: %v", r.CorrenteMaximaA)
	}
}

func TestConsumoPorCue(t *testing.T) {
	p := ProjetoDemo()
	if w := p.ConsumoW(&p.Cues[0]); w != 0 {
		t.Fatalf("blackout deveria ser 0 W, veio %v", w)
	}
	if w := p.ConsumoW(&p.Cues[1]); math.Abs(w-2500) > 0.01 {
		t.Fatalf("abertura: %v W", w)
	}
	if p.EnergiaKWh(5) <= 0 {
		t.Fatal("energia deveria ser positiva")
	}
}

func TestRaioDoFeixe(t *testing.T) {
	r := Refletor{AlturaM: 5, AnguloGraus: 36}
	esperado := 5 * math.Tan(18*math.Pi/180)
	if math.Abs(RaioDoFeixeM(r)-esperado) > 1e-9 {
		t.Fatal("raio do feixe errado")
	}
}

func TestValidacaoRejeita(t *testing.T) {
	p := ProjetoDemo()
	p.Refletores[0].Cor = "vermelho"
	if p.Validar() == nil {
		t.Fatal("cor inválida passou")
	}
	p = ProjetoDemo()
	p.Cues[1].Niveis["XX"] = 0.5
	if p.Validar() == nil {
		t.Fatal("cue com refletor desconhecido passou")
	}
	p = ProjetoDemo()
	p.Refletores[1].Dimmer = 1.4
	if p.Validar() == nil {
		t.Fatal("dimmer > 1 passou")
	}
}

func TestPlotEGraficoDeterministicos(t *testing.T) {
	p := ProjetoDemo()
	if p.PlotSVG(820) != p.PlotSVG(820) || p.GraficoSVG() != p.GraficoSVG() {
		t.Fatal("SVG não determinístico")
	}
	plot := p.PlotSVG(820)
	for _, trecho := range []string{"PLOT DE LUZ", "F1", "P1", "#ff5a7a"} {
		if !strings.Contains(plot, trecho) {
			t.Fatalf("plot sem %q", trecho)
		}
	}
	if !strings.Contains(p.GraficoSVG(), "4866 W") {
		t.Fatal("gráfico sem o pico da Q5")
	}
}

func TestCueList(t *testing.T) {
	cl := ProjetoDemo().CueList()
	for _, trecho := range []string{"Q1", "Blackout", "Q5", "Finale geral", "F2@100%"} {
		if !strings.Contains(cl, trecho) {
			t.Fatalf("cue list sem %q:\n%s", trecho, cl)
		}
	}
}
