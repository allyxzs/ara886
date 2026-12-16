<p align="center">
  <img src="assets/logo.svg" width="300" alt="Treliça de palco com três refletores acesos">
</p>

<h1 align="center">ARA 886 — Iluminação Cênica</h1>

<p align="center"><em>A treliça acende e o plot não sai da sala.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Cues Q2 a Q5 acendendo os refletores da treliça em sequência">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Treliça frontal com oito refletores e feixes coloridos sobre o piso de tábuas">
</p>

O **Iluminação Cênica** desenha o **plot de luz** do seu palco, organiza a
**cue list** da mesa e estima o **consumo elétrico** de cada cena —
para palco, foto ou instalação, **100% na sua máquina**, só com a
biblioteca padrão do Go, sem nuvem, sem conta, sem telemetria.

É o agente **886** da família ARA, na leva **8xx Criação & Mídia**.

## A estreia de demonstração

`./bin/ara886 demo` roda o projeto fictício *Noite de Estreia* (palco
10×7 m, data de referência 2026-12-16). Valores conferidos, sempre os mesmos:

| Medida | Valor |
|---|---|
| Refletores | 8 (3 fresnel, 2 elipsoidais, 2 LED, 1 PAR) |
| Cues | 5 (blackout → finale geral) |
| Potência instalada | 5.360 W |
| Consumo no nível padrão | 4.110 W |
| Cue mais pesada | Q5 Finale geral · 4.866 W · 22,1 A a 220 V |
| Energia estimada (5 min/cue) | 0,83 kWh |

O círculo de luz no piso sai da altura e do ângulo de abertura
(`raio = altura × tan(ângulo/2)`): o fresnel a 5,5 m com 36° abre
Ø 3,6 m; o LED de 50° a 4,5 m abre Ø 4,2 m.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Barras de consumo estimado por cue, geradas pelo próprio código Go">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara886 demo                                # estreia de demonstração
./bin/ara886 serve                               # treliça web em http://127.0.0.1:8860
./bin/ara886 plot exemplo/projeto-demo.json plot.svg   # planta do palco em SVG
./bin/ara886 cues exemplo/projeto-demo.json      # cue list com watts por cue
./bin/ara886 resumo exemplo/projeto-demo.json    # resumo JSON (consumo/corrente/energia)
./bin/ara886 grafico assets/grafico.svg          # gráfico de consumo por cue
make check                                       # testes + gráfico byte a byte
```

Na página, cada botão de cue acende os feixes da treliça com fade e
mostra watts e corrente da cena; o JSON do projeto pode ser editado e
recalculado na hora (plot em planta + cue list novos).

## Formato do projeto

JSON com `palco` (largura/profundidade em metros), `refletores`
(nome, tipo, posição `x_m`/`y_m`, altura, cor do gel `#RRGGBB`, ângulo,
potência, dimmer padrão e foco) e `cues` (número, nome, fade em
segundos e níveis 0–1 por refletor). Veja `exemplo/projeto-demo.json`.
A validação rejeita cor fora de `#RRGGBB`, dimmer fora de 0–1, cue
citando refletor desconhecido e posição longe demais do palco.

## API local

Servidor só em `127.0.0.1:8860`:

- `GET /api/health` → `{"ok":true,"agente":"ara886","porta":8860}`
- `GET /api/demo` → projeto, resumo, `plot_svg` e `cue_list` da demo
- `POST /api/plot` com o JSON do projeto → resumo, plot SVG e cue list
  (422 com o motivo se o projeto for inválido)

## Testes

```sh
go vet ./... && go test ./... -count=1
```

Cobrem resumo/consumo por cue, raio do feixe, validações, plot e
gráfico determinísticos, cue list e o servidor (health/demo/POST/página).

## Privacidade e ressalva

Nada sai da máquina: sem rede externa, sem CDN, sem telemetria. A
estimativa elétrica é potência × dimmer — **não substitui o projeto
elétrico**: confira disjuntor, cabeamento e aterramento com um
eletricista antes de ligar o rig.

## Licença

MIT © 2026 allyxzs
