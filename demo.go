package main

import (
	"fmt"
	"strings"
)

// EpisodioDemo é a pauta fictícia e fixa da demonstração.
func EpisodioDemo() Episodio {
	return Episodio{
		Programa:     "Rádio Quintal",
		Numero:       42,
		Titulo:       "A horta que virou bairro",
		Apresentador: "Marina",
		Descricao:    "Como um mutirão de horta comunitária mudou a rua inteira: sementes, conflitos e colheita.",
		Data:         "2026-12-12",
		AudioURL:     "https://exemplo.invalid/radio-quintal/ep42.mp3",
		AudioBytes:   28400000,
		Blocos: []Bloco{
			{"Abertura", "abertura", 90, "Saudação e manchete do episódio."},
			{"A história da horta", "quadro", 720, "Da primeira enxada ao mutirão de sábado."},
			{"Entrevista com Dona Cida", "entrevista", 1080, "Fundadora da horta; microfone de lapela."},
			{"Recados da comunidade", "recados", 300, "Feira de troca de sementes no domingo."},
			{"Fechamento", "fechamento", 120, "Créditos e chamada do próximo episódio."},
		},
	}
}

func episodioAnterior() Episodio {
	ep := EpisodioDemo()
	ep.Numero = 41
	ep.Titulo = "O sino da capela"
	ep.Data = "2026-12-05"
	ep.AudioURL = "https://exemplo.invalid/radio-quintal/ep41.mp3"
	ep.AudioBytes = 25100000
	return ep
}

// FeedDemo gera o feed com os dois episódios fictícios.
func FeedDemo() ([]byte, error) {
	return FeedRSS("Rádio Quintal", "https://exemplo.invalid/radio-quintal",
		"Histórias do bairro contadas por quem mora nele.", "Marina",
		"https://exemplo.invalid/radio-quintal/capa.jpg",
		[]Episodio{episodioAnterior(), EpisodioDemo()})
}

func rodarDemo() string {
	ep := EpisodioDemo()
	var b strings.Builder
	b.WriteString("ARA 808 — Podcasts · demonstração (pauta fictícia, valores fixos)\n\n")
	fmt.Fprintf(&b, "%s %d — %s (apresentação de %s, %s)\n",
		ep.Programa, ep.Numero, ep.Titulo, ep.Apresentador, ep.Data)
	fmt.Fprintf(&b, "Duração total da pauta: %s (%d s) em %d blocos\n\n",
		FormatarTempo(ep.DuracaoTotalSeg()), ep.DuracaoTotalSeg(), len(ep.Blocos))
	b.WriteString("Capítulos (marcas para a descrição):\n")
	b.WriteString(ep.MarcasDescricao())
	caps, _ := ep.CapitulosJSON()
	fmt.Fprintf(&b, "\nCapítulos Podcasting 2.0 (JSON): %d bytes, %d capítulos\n", len(caps), len(ep.Capitulos()))
	feed, _ := FeedDemo()
	fmt.Fprintf(&b, "Feed RSS do programa: %d bytes, 2 episódios (42 antes do 41), com itunes:duration %s\n",
		len(feed), FormatarTempo(ep.DuracaoTotalSeg()))
	notas := ep.ShowNotes()
	fmt.Fprintf(&b, "Show notes em Markdown: %d bytes, %d capítulos listados\n", len(notas), len(ep.Capitulos()))
	abertura := ep.RoteiroAbertura()
	fmt.Fprintf(&b, "\nAbertura sugerida (%d s de fala estimada):\n  %s\n", EstimarTempoFala(abertura), abertura)
	fechamento := ep.RoteiroFechamento()
	fmt.Fprintf(&b, "Fechamento sugerido (%d s de fala estimada):\n  %s\n", EstimarTempoFala(fechamento), fechamento)

	loud, err := AnalisarWAV(GerarWAVDemo())
	if err == nil {
		fmt.Fprintf(&b, "\nLoudness do WAV de teste (3 s, seno 220 Hz: 1 s a 0,5, 1 s a 0,25, 1 s de silêncio):\n")
		fmt.Fprintf(&b, "  RMS geral %.2f dBFS · pico %.2f dBFS · ganho sugerido %+.2f dB (alvo ~-16 LUFS)\n",
			loud.RMSdBFS, loud.PicoDBFS, loud.GanhoSugerido)
		partes := make([]string, len(loud.JanelasRMS))
		for i, j := range loud.JanelasRMS {
			partes[i] = fmt.Sprintf("%.2f", j)
		}
		fmt.Fprintf(&b, "  RMS por segundo (dBFS): %s\n", strings.Join(partes, " · "))
	}
	return b.String()
}
