package main

import (
	"encoding/json"
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

func TestPautaDemo(t *testing.T) {
	ep := EpisodioDemo()
	if err := ep.validar(); err != nil {
		t.Fatal(err)
	}
	if ep.DuracaoTotalSeg() != 2310 { // 90+720+1080+300+120
		t.Errorf("duração = %d, esperava 2310", ep.DuracaoTotalSeg())
	}
	if FormatarTempo(2310) != "38:30" || FormatarTempo(3661) != "1:01:01" || FormatarTempo(0) != "00:00" {
		t.Error("FormatarTempo errado")
	}
	esperadas := "00:00 Abertura\n01:30 A história da horta\n13:30 Entrevista com Dona Cida\n31:30 Recados da comunidade\n36:30 Fechamento\n"
	if ep.MarcasDescricao() != esperadas {
		t.Errorf("marcas:\n%s", ep.MarcasDescricao())
	}
}

func TestCapitulosJSON(t *testing.T) {
	dados, err := EpisodioDemo().CapitulosJSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version  string     `json:"version"`
		Chapters []Capitulo `json:"chapters"`
	}
	if err := json.Unmarshal(dados, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != "1.2.0" || len(doc.Chapters) != 5 {
		t.Errorf("doc = %+v", doc)
	}
	if doc.Chapters[2].StartTime != 810 || doc.Chapters[2].Title != "Entrevista com Dona Cida" {
		t.Errorf("capítulo 3 = %+v", doc.Chapters[2])
	}
}

func TestFeedRSS(t *testing.T) {
	feed, err := FeedDemo()
	if err != nil {
		t.Fatal(err)
	}
	texto := string(feed)
	for _, trecho := range []string{
		`<rss version="2.0"`, "xmlns:itunes", "xmlns:podcast",
		"<title>Rádio Quintal</title>", "<language>pt-BR</language>",
		"<itunes:author>Marina</itunes:author>",
		"<title>42 — A horta que virou bairro</title>",
		"<itunes:duration>38:30</itunes:duration>",
		"<itunes:episode>42</itunes:episode>",
		`length="28400000"`, `type="audio/mpeg"`,
		"ep42-capitulos.json", "application/json+chapters",
		"13:30 Entrevista com Dona Cida",
	} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("feed sem %q", trecho)
		}
	}
	// XML bem formado e episódio novo antes do antigo
	var generico any
	dec := xml.NewDecoder(strings.NewReader(texto))
	_ = generico
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("XML inválido: %v", err)
			}
			break
		}
	}
	if strings.Index(texto, "42 —") > strings.Index(texto, "41 —") {
		t.Error("episódio 42 deveria vir antes do 41")
	}
}

func TestShowNotesERoteiros(t *testing.T) {
	ep := EpisodioDemo()
	notas := ep.ShowNotes()
	for _, trecho := range []string{"# Rádio Quintal 42", "- `13:30` Entrevista", "### Fechamento (fechamento, 02:00)"} {
		if !strings.Contains(notas, trecho) {
			t.Errorf("show notes sem %q", trecho)
		}
	}
	if !strings.Contains(ep.RoteiroAbertura(), "episódio 42") ||
		!strings.Contains(ep.RoteiroFechamento(), "próximo episódio") {
		t.Error("roteiros sem os trechos esperados")
	}
	// 150 palavras a 150 ppm = 60 s
	if EstimarTempoFala(strings.Repeat("palavra ", 150)) != 60 {
		t.Error("estimativa de fala errada")
	}
	if EstimarTempoFala("") != 0 {
		t.Error("texto vazio deveria dar 0")
	}
}

func TestLoudnessDemo(t *testing.T) {
	loud, err := AnalisarWAV(GerarWAVDemo())
	if err != nil {
		t.Fatal(err)
	}
	// seno 0,5 → RMS 0,3536 → -9,03 dBFS; seno 0,25 → -15,05; silêncio → -Inf
	if loud.RMSdBFS != -12.83 || loud.PicoDBFS != -6.02 {
		t.Errorf("RMS %.2f pico %.2f", loud.RMSdBFS, loud.PicoDBFS)
	}
	if len(loud.JanelasRMS) != 3 || loud.JanelasRMS[0] != -9.03 || loud.JanelasRMS[1] != -15.05 ||
		!math.IsInf(loud.JanelasRMS[2], -1) {
		t.Errorf("janelas = %v", loud.JanelasRMS)
	}
	if loud.GanhoSugerido != -3.17 { // -16 - (-12,83)
		t.Errorf("ganho = %.2f", loud.GanhoSugerido)
	}
	if loud.DuracaoSeg != 3 || loud.Canais != 1 || loud.TaxaHz != 44100 {
		t.Errorf("metadados = %+v", loud)
	}
	if _, err := AnalisarWAV([]byte("não é wav")); err == nil {
		t.Error("lixo deveria falhar")
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := rodarDemo(), rodarDemo()
	if a != b {
		t.Error("demo não determinística")
	}
	for _, trecho := range []string{"38:30 (2310 s)", "RMS geral -12.83 dBFS", "ganho sugerido -3.17 dB"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Entrevista com Dona") {
		t.Error("gráfico não determinístico ou sem rótulo")
	}
}

func TestValidacao(t *testing.T) {
	ep := EpisodioDemo()
	ep.Blocos = nil
	if ep.validar() == nil {
		t.Error("pauta vazia deveria falhar")
	}
	ep = EpisodioDemo()
	ep.Blocos[0].DuracaoSeg = 0
	if ep.validar() == nil {
		t.Error("bloco de 0 s deveria falhar")
	}
	ep = EpisodioDemo()
	ep.Data = "12/12/2026"
	if ep.validar() == nil {
		t.Error("data fora do formato deveria falhar")
	}
}
