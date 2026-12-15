package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 808 — Podcasts
A placa acende, a pauta vira episódio: tudo 100% local.

Uso:
  ara808 demo               pauta fictícia determinística (Rádio Quintal 42)
  ara808 pauta [arquivo]    pauta em JSON (padrão: exemplo/pauta-exemplo.json)
                            → duração, capítulos e marcas
  ara808 capitulos          capítulos Podcasting 2.0 (JSON) da demo
  ara808 feed               feed RSS do programa da demo (XML com iTunes)
  ara808 notas              show notes em Markdown da demo
  ara808 loudness <arq.wav> RMS/pico em dBFS e ganho sugerido de um WAV PCM
  ara808 serve [porta]      cabine web em http://127.0.0.1:8080 (só local)
  ara808 grafico [arquivo]  linha de blocos em SVG (padrão: assets/grafico.svg)
  ara808 --version          mostra a versão
  ara808 --help             esta ajuda

Nada sai desta máquina: sem nuvem, sem conta, sem telemetria.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	erro := func(err error) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 808 Podcasts %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			erro(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "capitulos":
		caps, err := EpisodioDemo().CapitulosJSON()
		if err != nil {
			erro(err)
		}
		os.Stdout.Write(caps)
	case "feed":
		feed, err := FeedDemo()
		if err != nil {
			erro(err)
		}
		os.Stdout.Write(feed)
	case "notas":
		fmt.Print(EpisodioDemo().ShowNotes())
	case "pauta":
		arquivo := "exemplo/pauta-exemplo.json"
		if len(args) > 1 {
			arquivo = args[1]
		}
		dados, err := os.ReadFile(arquivo)
		if err != nil {
			erro(err)
		}
		var ep Episodio
		if err := json.Unmarshal(dados, &ep); err != nil {
			erro(fmt.Errorf("JSON inválido em %s: %w", arquivo, err))
		}
		if err := ep.validar(); err != nil {
			erro(err)
		}
		fmt.Printf("%s %d — %s\nDuração total: %s (%d s) em %d blocos\n\nCapítulos:\n%s",
			ep.Programa, ep.Numero, ep.Titulo, FormatarTempo(ep.DuracaoTotalSeg()),
			ep.DuracaoTotalSeg(), len(ep.Blocos), ep.MarcasDescricao())
	case "loudness":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara808 loudness <arquivo.wav>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			erro(err)
		}
		loud, err := AnalisarWAV(dados)
		if err != nil {
			erro(err)
		}
		fmt.Printf("%s: %.2f s · %d canal(is) · %d Hz\nRMS geral %.2f dBFS · pico %.2f dBFS · ganho sugerido %+.2f dB (alvo ~-16 LUFS)\n",
			args[1], loud.DuracaoSeg, loud.Canais, loud.TaxaHz,
			loud.RMSdBFS, loud.PicoDBFS, loud.GanhoSugerido)
		for i, j := range loud.JanelasRMS {
			fmt.Printf("  segundo %d: RMS %.2f dBFS\n", i+1, j)
		}
	case "serve", "servir":
		porta := 8080
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			erro(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
