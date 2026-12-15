<p align="center">
  <img src="assets/logo.svg" width="96" alt="Placa NO AR acesa sobre microfone de estúdio com pop filter">
</p>

<h1 align="center">ARA 808 — Podcasts</h1>

<p align="center"><em>A placa acende, a pauta vira episódio.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Cabine de rádio: a placa NO AR pisca, o relógio de estúdio anda e os cartuchos da pauta entram um a um">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Cabine com microfone, relógio e as cartucheiras da pauta do Rádio Quintal 42">
</p>

O **Podcasts** cuida da **pauta, gravação, edição e publicação de
episódios** 100% na sua máquina: pauta com blocos e tempos estimados,
capítulos no formato **Podcasting 2.0** (JSON) e marcas para a
descrição, **feed RSS de podcast** válido com tags iTunes, **show
notes** em Markdown, **loudness aproximado** de arquivos WAV e
roteiros de abertura/fechamento por modelo. Nada sai do computador —
sem nuvem, sem conta, sem telemetria.

É o agente **808** da família ARA 8xx (Criação & Mídia): Go só com a
biblioteca padrão, sem dependências.

## A demonstração

`./bin/ara808 demo` monta a pauta fictícia do **Rádio Quintal 42 —
"A horta que virou bairro"** (apresentação de Marina, 2026-12-12) e
imprime sempre os mesmos valores, em qualquer máquina:

| Bloco | Tipo | Início | Duração |
|---|---|---|---|
| Abertura | abertura | 00:00 | 01:30 |
| A história da horta | quadro | 01:30 | 12:00 |
| Entrevista com Dona Cida | entrevista | 13:30 | 18:00 |
| Recados da comunidade | recados | 31:30 | 05:00 |
| Fechamento | fechamento | 36:30 | 02:00 |

- **Duração total da pauta: 38:30 (2310 s)** em 5 blocos.
- Capítulos Podcasting 2.0 (JSON): **497 bytes**, 5 capítulos
  (`startTime` 0, 90, 810, 1890, 2190).
- Feed RSS do programa: **2434 bytes**, 2 episódios (42 antes do 41),
  com `itunes:duration` **38:30**, enclosure de 28 400 000 bytes e
  `podcast:chapters` apontando para o JSON de capítulos.
- Show notes em Markdown: **794 bytes**, com capítulos e pauta.
- Abertura sugerida: **17 s** de fala estimada; fechamento: **16 s**
  (estimativa a 150 palavras/minuto).
- Loudness do WAV de teste (3 s, seno de 220 Hz: 1 s a 0,5, 1 s a
  0,25, 1 s de silêncio): **RMS geral −12,83 dBFS**, **pico −6,02
  dBFS**, RMS por segundo **−9,03 · −15,05 · −∞ dBFS** e **ganho
  sugerido de −3,17 dB** para o alvo de ~−16 LUFS dos players.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Linha de blocos do episódio: cada cartucho proporcional à duração, com início e tempo">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara808 demo                 # pauta fictícia determinística
./bin/ara808 pauta                # lê exemplo/pauta-exemplo.json
./bin/ara808 pauta minha.json     # sua pauta em JSON → duração e capítulos
./bin/ara808 capitulos            # capítulos Podcasting 2.0 (JSON) da demo
./bin/ara808 feed                 # feed RSS do programa (XML)
./bin/ara808 notas                # show notes em Markdown
./bin/ara808 loudness ep42.wav    # RMS/pico em dBFS e ganho sugerido
./bin/ara808 serve                # cabine web em http://127.0.0.1:8080
./bin/ara808 grafico              # regenera assets/grafico.svg
./bin/ara808 --help               # ajuda completa
```

O lançador `bin/ara808` compila o binário na primeira chamada (e
quando o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`.

### A pauta em JSON

```json
{
  "programa": "Rádio Quintal", "numero": 42,
  "titulo": "A horta que virou bairro", "apresentador": "Marina",
  "descricao": "Como um mutirão de horta comunitária mudou a rua.",
  "data": "2026-12-12",
  "audio_url": "https://exemplo.invalid/radio-quintal/ep42.mp3",
  "audio_bytes": 28400000,
  "blocos": [
    {"titulo": "Abertura", "tipo": "abertura", "duracao_seg": 90,
     "notas": "Saudação e manchete do episódio."}
  ]
}
```

O exemplo completo está em `exemplo/pauta-exemplo.json`.

### Loudness honesto

`loudness` lê WAV PCM de 8/16/24/32 bits (qualquer número de canais)
e calcula RMS geral e por segundo, pico em dBFS e o ganho sugerido
para ~−16 LUFS, com teto para o pico não passar de −1 dBFS. É uma
**aproximação por RMS, sem a ponderação K do BS.1770** — serve para
não publicar episódio baixinho nem estourado, não substitui a medição
certificada de loudness integrado.

## A cabine web

`./bin/ara808 serve` acende a cabine em **http://127.0.0.1:8080** —
só nesta máquina, nunca na rede. A interface é uma **cabine de
rádio**: microfone de estúdio com pop filter, **relógio de estúdio**
andando, **placa NO AR** acesa (dá para apagar), medidor VU animado
e as **cartucheiras** com os blocos da pauta — clique num cartucho
para marcá-lo no ar, encaixe blocos novos pelo formulário e peça os
capítulos JSON, as marcas da descrição, as show notes ou o feed RSS,
tudo calculado pela API local. Desenhada à mão em CSS/SVG, fontes do
sistema, zero CDN — funciona offline.

### API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a cabine (HTML) |
| `/api/health` | GET | `{"status":"ok", ...}` |
| `/api/demo` | GET | episódio da demo com capítulos, marcas, roteiros e loudness |
| `/api/feed` | GET | feed RSS do programa (`application/rss+xml`) |
| `/api/capitulos` | GET | capítulos Podcasting 2.0 (`application/json+chapters`) |
| `/api/pauta` | POST | episódio em JSON → duração, capítulos, marcas, show notes e roteiros |

Respostas: `200` sucesso, `400` JSON/pauta inválidos, `404` rota
desconhecida, `405` método errado. O corpo do POST é limitado a
64 KB, toda resposta leva `Cache-Control: no-store` e o servidor
**não registra requisições**.

```sh
curl -s -X POST http://127.0.0.1:8080/api/pauta \
  -H 'Content-Type: application/json' \
  -d @exemplo/pauta-exemplo.json
```

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico byte a byte + demo
```

Os testes cobrem a pauta da demo (2310 s, marcas exatas), os capítulos
JSON, o feed RSS (tags iTunes, ordem dos episódios, XML bem formado),
show notes e roteiros, o loudness do WAV sintético (valores
calculáveis à mão), a demo determinística e o servidor (health, demo,
feed, capítulos, POST de pauta, 400/404/405).

## Privacidade

Tudo roda localmente: a pauta, o feed e o áudio analisado nunca saem
desta máquina. O servidor escuta só em `127.0.0.1`, não registra
requisições e responde sempre com `Cache-Control: no-store`. As URLs
do exemplo apontam para `exemplo.invalid` de propósito — troque pelas
do seu hospedeiro quando for publicar de verdade.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
