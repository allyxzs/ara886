package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"
const porta = 8860

func lerProjeto(caminho string) (Projeto, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Projeto{}, err
	}
	var p Projeto
	if err := json.Unmarshal(dados, &p); err != nil {
		return Projeto{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return p, p.Validar()
}

func demo() {
	p := ProjetoDemo()
	r := p.Resumir()
	fmt.Println("ARA 886 — Iluminação Cênica · demo determinística (2026-12-16)")
	fmt.Printf("Projeto: %s · palco %.0f×%.0f m\n", p.Nome, p.Palco.LarguraM, p.Palco.ProfundidadeM)
	fmt.Printf("%d refletores · %d cues · %.0f W instalados\n", r.Refletores, r.Cues, r.PotenciaInstaladaW)
	fmt.Printf("Consumo no nível padrão: %.0f W\n", r.ConsumoPadraoW)
	fmt.Printf("Cue mais pesada: Q%d com %.0f W (%.1f A a 220 V)\n", r.CueMaisPesada, r.ConsumoMaximoW, r.CorrenteMaximaA)
	fmt.Printf("Energia estimada do show (5 min/cue): %.2f kWh\n", r.EnergiaShowKWh)
	for _, ref := range p.Refletores {
		fmt.Printf("  %s %-10s %s ângulo %.0f° · círculo no piso Ø %.1f m · %.0f W\n",
			ref.Nome, ref.Tipo, ref.Cor, ref.AnguloGraus, 2*RaioDoFeixeM(ref), ref.PotenciaW)
	}
	fmt.Print(p.CueList())
}

func uso() {
	fmt.Println(`ARA 886 — Iluminação Cênica (local/privado, 127.0.0.1:8860)
Uso:
  ara886 demo                          demonstração determinística
  ara886 plot <projeto.json> [saida.svg]  plot de luz em SVG (stdout se sem saída)
  ara886 cues <projeto.json>           cue list + consumo por cue
  ara886 resumo <projeto.json>         resumo JSON (consumo, corrente, energia)
  ara886 grafico [saida.svg]           gráfico de consumo por cue da demo
  ara886 serve                         interface web em http://127.0.0.1:8860
  ara886 --version`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	erro := func(err error) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara886", versao)
	case "demo":
		demo()
	case "grafico":
		svg := ProjetoDemo().GraficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				erro(err)
			}
			fmt.Println("gráfico gravado em", args[1])
		} else {
			fmt.Print(svg)
		}
	case "plot", "cues", "resumo":
		if len(args) < 2 {
			erro(fmt.Errorf("informe o arquivo JSON do projeto"))
		}
		p, err := lerProjeto(args[1])
		if err != nil {
			erro(err)
		}
		switch args[0] {
		case "plot":
			svg := p.PlotSVG(820)
			if len(args) > 2 {
				if err := os.WriteFile(args[2], []byte(svg), 0o644); err != nil {
					erro(err)
				}
				fmt.Println("plot gravado em", args[2])
			} else {
				fmt.Print(svg)
			}
		case "cues":
			fmt.Print(p.CueList())
		case "resumo":
			saida, _ := json.MarshalIndent(p.Resumir(), "", "  ")
			fmt.Println(string(saida))
		}
	case "serve":
		if err := servir(); err != nil {
			erro(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}
