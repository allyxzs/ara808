package main

// Núcleo do ARA 808 — Podcasts: pauta com blocos e tempos estimados,
// capítulos Podcasting 2.0 (JSON) e marcas para a descrição, feed RSS
// de podcast com tags iTunes, show notes em Markdown, loudness
// aproximado de WAV PCM e roteiros de abertura/fechamento.
// Tudo local e determinístico: nenhum byte sai desta máquina.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Bloco é um trecho do episódio (abertura, entrevista, quadro, vinheta…).
type Bloco struct {
	Titulo     string `json:"titulo"`
	Tipo       string `json:"tipo"` // abertura, entrevista, quadro, vinheta, recados, fechamento…
	DuracaoSeg int    `json:"duracao_seg"`
	Notas      string `json:"notas,omitempty"`
}

// Episodio reúne os metadados e a pauta de um episódio.
type Episodio struct {
	Programa     string  `json:"programa"`
	Numero       int     `json:"numero"`
	Titulo       string  `json:"titulo"`
	Apresentador string  `json:"apresentador"`
	Descricao    string  `json:"descricao"`
	Data         string  `json:"data"` // AAAA-MM-DD
	AudioURL     string  `json:"audio_url"`
	AudioBytes   int64   `json:"audio_bytes"`
	Blocos       []Bloco `json:"blocos"`
}

func (e Episodio) validar() error {
	if strings.TrimSpace(e.Programa) == "" || strings.TrimSpace(e.Titulo) == "" {
		return fmt.Errorf("programa e título são obrigatórios")
	}
	if e.Numero < 1 {
		return fmt.Errorf("número do episódio deve ser >= 1")
	}
	if len(e.Blocos) == 0 {
		return fmt.Errorf("a pauta precisa de ao menos um bloco")
	}
	for i, b := range e.Blocos {
		if strings.TrimSpace(b.Titulo) == "" {
			return fmt.Errorf("bloco %d sem título", i+1)
		}
		if b.DuracaoSeg <= 0 {
			return fmt.Errorf("bloco %q com duração inválida (%ds)", b.Titulo, b.DuracaoSeg)
		}
	}
	if _, err := time.Parse("2006-01-02", e.Data); err != nil {
		return fmt.Errorf("data %q fora do formato AAAA-MM-DD", e.Data)
	}
	return nil
}

// DuracaoTotalSeg soma os blocos da pauta.
func (e Episodio) DuracaoTotalSeg() int {
	total := 0
	for _, b := range e.Blocos {
		total += b.DuracaoSeg
	}
	return total
}

// Capitulo é um capítulo no formato Podcasting 2.0.
type Capitulo struct {
	StartTime int    `json:"startTime"`
	Title     string `json:"title"`
	TOC       bool   `json:"toc,omitempty"`
}

// Capitulos deriva os capítulos dos blocos (início acumulado de cada um).
func (e Episodio) Capitulos() []Capitulo {
	caps := make([]Capitulo, 0, len(e.Blocos))
	acum := 0
	for _, b := range e.Blocos {
		caps = append(caps, Capitulo{StartTime: acum, Title: b.Titulo, TOC: true})
		acum += b.DuracaoSeg
	}
	return caps
}

// CapitulosJSON gera o arquivo de capítulos Podcasting 2.0 (versão 1.2.0).
func (e Episodio) CapitulosJSON() ([]byte, error) {
	if err := e.validar(); err != nil {
		return nil, err
	}
	doc := struct {
		Version  string     `json:"version"`
		Chapters []Capitulo `json:"chapters"`
	}{"1.2.0", e.Capitulos()}
	saida, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(saida, '\n'), nil
}

// FormatarTempo devolve MM:SS (ou H:MM:SS a partir de uma hora).
func FormatarTempo(seg int) string {
	if seg < 0 {
		seg = 0
	}
	h, m, s := seg/3600, (seg%3600)/60, seg%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// MarcasDescricao gera as marcas de tempo que os players leem da descrição.
func (e Episodio) MarcasDescricao() string {
	var b strings.Builder
	for _, c := range e.Capitulos() {
		fmt.Fprintf(&b, "%s %s\n", FormatarTempo(c.StartTime), c.Title)
	}
	return b.String()
}

// EstimarTempoFala estima segundos de fala a ~150 palavras/minuto,
// ritmo confortável de locução em português.
func EstimarTempoFala(texto string) int {
	palavras := len(strings.Fields(texto))
	if palavras == 0 {
		return 0
	}
	return int(math.Round(float64(palavras) / 150.0 * 60.0))
}

// --- Feed RSS de podcast (RSS 2.0 + iTunes + Podcasting 2.0) ---

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Itunes  string     `xml:"xmlns:itunes,attr"`
	Podcast string     `xml:"xmlns:podcast,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Author      string    `xml:"itunes:author"`
	Explicit    string    `xml:"itunes:explicit"`
	Category    rssCat    `xml:"itunes:category"`
	Image       rssImage  `xml:"itunes:image"`
	Items       []rssItem `xml:"item"`
}

type rssCat struct {
	Text string `xml:"text,attr"`
}

type rssImage struct {
	Href string `xml:"href,attr"`
}

type rssItem struct {
	Title       string      `xml:"title"`
	Description string      `xml:"description"`
	PubDate     string      `xml:"pubDate"`
	GUID        rssGUID     `xml:"guid"`
	Enclosure   rssEncl     `xml:"enclosure"`
	Duration    string      `xml:"itunes:duration"`
	Episode     int         `xml:"itunes:episode"`
	Explicit    string      `xml:"itunes:explicit"`
	Chapters    rssChapters `xml:"podcast:chapters"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type rssEncl struct {
	URL    string `xml:"url,attr"`
	Length int64  `xml:"length,attr"`
	Type   string `xml:"type,attr"`
}

type rssChapters struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

// FeedRSS monta o feed válido do programa com os episódios dados
// (ordenados do mais novo para o mais antigo, como pedem os players).
func FeedRSS(programa, site, descricao, autor, capa string, episodios []Episodio) ([]byte, error) {
	if len(episodios) == 0 {
		return nil, fmt.Errorf("feed sem episódios")
	}
	ordenados := append([]Episodio(nil), episodios...)
	sort.Slice(ordenados, func(i, j int) bool { return ordenados[i].Numero > ordenados[j].Numero })
	feed := rssFeed{
		Version: "2.0",
		Itunes:  "http://www.itunes.com/dtds/podcast-1.0.dtd",
		Podcast: "https://podcastindex.org/namespace/1.0",
		Atom:    "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title: programa, Link: site, Description: descricao,
			Language: "pt-BR", Author: autor, Explicit: "false",
			Category: rssCat{Text: "Society & Culture"},
			Image:    rssImage{Href: capa},
		},
	}
	for _, ep := range ordenados {
		if err := ep.validar(); err != nil {
			return nil, err
		}
		data, _ := time.Parse("2006-01-02", ep.Data)
		pub := data.Add(9 * time.Hour).UTC().Format("Mon, 02 Jan 2006 15:04:05 -0700")
		desc := ep.Descricao + "\n\nCapítulos:\n" + strings.TrimRight(ep.MarcasDescricao(), "\n")
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       fmt.Sprintf("%d — %s", ep.Numero, ep.Titulo),
			Description: desc,
			PubDate:     pub,
			GUID:        rssGUID{IsPermaLink: "false", Value: fmt.Sprintf("ara808-%s-%d", slug(programa), ep.Numero)},
			Enclosure:   rssEncl{URL: ep.AudioURL, Length: ep.AudioBytes, Type: "audio/mpeg"},
			Duration:    FormatarTempo(ep.DuracaoTotalSeg()),
			Episode:     ep.Numero,
			Explicit:    "false",
			Chapters:    rssChapters{URL: strings.TrimSuffix(ep.AudioURL, ".mp3") + "-capitulos.json", Type: "application/json+chapters"},
		})
	}
	corpo, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(corpo, '\n')...), nil
}

func slug(s string) string {
	acentos := map[rune]rune{
		'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'é': 'e', 'ê': 'e',
		'í': 'i', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ú': 'u', 'ç': 'c',
	}
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if sem, ok := acentos[r]; ok {
			r = sem
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-':
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// ShowNotes gera as notas do episódio em Markdown, prontas para publicar.
func (e Episodio) ShowNotes() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %d — %s\n\n", e.Programa, e.Numero, e.Titulo)
	fmt.Fprintf(&b, "%s\n\n", e.Descricao)
	fmt.Fprintf(&b, "**Apresentação:** %s · **Data:** %s · **Duração:** %s\n\n",
		e.Apresentador, e.Data, FormatarTempo(e.DuracaoTotalSeg()))
	b.WriteString("## Capítulos\n\n")
	for _, c := range e.Capitulos() {
		fmt.Fprintf(&b, "- `%s` %s\n", FormatarTempo(c.StartTime), c.Title)
	}
	b.WriteString("\n## Pauta\n\n")
	for _, bloco := range e.Blocos {
		fmt.Fprintf(&b, "### %s (%s, %s)\n\n", bloco.Titulo, bloco.Tipo, FormatarTempo(bloco.DuracaoSeg))
		if bloco.Notas != "" {
			fmt.Fprintf(&b, "%s\n\n", bloco.Notas)
		}
	}
	return b.String()
}

// RoteiroAbertura monta a abertura falada a partir de um modelo.
func (e Episodio) RoteiroAbertura() string {
	primeiro := ""
	if len(e.Blocos) > 1 {
		primeiro = e.Blocos[1].Titulo
	}
	return fmt.Sprintf("Olá, eu sou %s e este é o %s, episódio %d: %s. "+
		"Hoje a gente conversa sobre %s. Pega o café, ajusta o fone e vem comigo — o programa tem %s de duração.",
		e.Apresentador, e.Programa, e.Numero, e.Titulo, strings.ToLower(primeiro),
		FormatarTempo(e.DuracaoTotalSeg()))
}

// RoteiroFechamento monta o fechamento falado a partir de um modelo.
func (e Episodio) RoteiroFechamento() string {
	return fmt.Sprintf("E assim a gente fecha o episódio %d do %s. Se você gostou, "+
		"compartilha com alguém que precisa ouvir isso e deixa sua avaliação no seu player. "+
		"Eu sou %s e a gente se ouve no próximo episódio. Até lá!",
		e.Numero, e.Programa, e.Apresentador)
}

// --- Loudness aproximado de WAV PCM ---

// Loudness resume nível RMS/pico (dBFS) e o ganho sugerido para o alvo
// de -16 LUFS usado por vários players (aproximação por RMS, sem
// ponderação K — honesto: é estimativa, não medição BS.1770).
type Loudness struct {
	Amostras      int       `json:"amostras"`
	Canais        int       `json:"canais"`
	TaxaHz        int       `json:"taxa_hz"`
	DuracaoSeg    float64   `json:"duracao_seg"`
	RMSdBFS       float64   `json:"rms_dbfs"`
	PicoDBFS      float64   `json:"pico_dbfs"`
	JanelasRMS    []float64 `json:"janelas_rms_dbfs"`  // RMS por segundo
	GanhoSugerido float64   `json:"ganho_sugerido_db"` // para ~-16 LUFS
}

func dbfs(v float64) float64 {
	if v <= 0 {
		return math.Inf(-1)
	}
	return 20 * math.Log10(v)
}

// AnalisarWAV lê um WAV PCM (8/16/24/32 bits, qualquer nº de canais)
// e calcula RMS geral, pico e RMS por janela de 1 segundo.
func AnalisarWAV(dados []byte) (Loudness, error) {
	if len(dados) < 44 || string(dados[0:4]) != "RIFF" || string(dados[8:12]) != "WAVE" {
		return Loudness{}, fmt.Errorf("arquivo não é um WAV RIFF válido")
	}
	var canais, taxa, bits, formato int
	var pcm []byte
	for pos := 12; pos+8 <= len(dados); {
		id := string(dados[pos : pos+4])
		tam := int(binary.LittleEndian.Uint32(dados[pos+4 : pos+8]))
		if pos+8+tam > len(dados) {
			tam = len(dados) - pos - 8
		}
		corpo := dados[pos+8 : pos+8+tam]
		switch id {
		case "fmt ":
			if tam >= 16 {
				formato = int(binary.LittleEndian.Uint16(corpo[0:2]))
				canais = int(binary.LittleEndian.Uint16(corpo[2:4]))
				taxa = int(binary.LittleEndian.Uint32(corpo[4:8]))
				bits = int(binary.LittleEndian.Uint16(corpo[14:16]))
			}
		case "data":
			pcm = corpo
		}
		pos += 8 + tam
		if tam%2 == 1 {
			pos++
		}
	}
	if formato != 1 {
		return Loudness{}, fmt.Errorf("formato WAV %d não suportado (só PCM=1)", formato)
	}
	if canais < 1 || taxa < 1 || pcm == nil {
		return Loudness{}, fmt.Errorf("WAV sem fmt/data utilizáveis")
	}
	bytesAmostra := bits / 8
	if bytesAmostra < 1 || bytesAmostra > 4 {
		return Loudness{}, fmt.Errorf("profundidade de %d bits não suportada", bits)
	}
	quadros := len(pcm) / (bytesAmostra * canais)
	if quadros == 0 {
		return Loudness{}, fmt.Errorf("WAV sem amostras")
	}
	ler := func(i int) float64 {
		off := i * bytesAmostra
		switch bits {
		case 8:
			return (float64(pcm[off]) - 128) / 128
		case 16:
			return float64(int16(binary.LittleEndian.Uint16(pcm[off:]))) / 32768
		case 24:
			v := int32(pcm[off]) | int32(pcm[off+1])<<8 | int32(pcm[off+2])<<16
			if v&0x800000 != 0 {
				v |= ^0xffffff
			}
			return float64(v) / 8388608
		default: // 32
			return float64(int32(binary.LittleEndian.Uint32(pcm[off:]))) / 2147483648
		}
	}
	var somaQuadrados, pico float64
	janelas := []float64{}
	var somaJanela float64
	contadorJanela := 0
	for q := 0; q < quadros; q++ {
		var somaQuadro float64
		for c := 0; c < canais; c++ {
			v := ler(q*canais + c)
			somaQuadro += v * v
			if math.Abs(v) > pico {
				pico = math.Abs(v)
			}
		}
		energia := somaQuadro / float64(canais)
		somaQuadrados += energia
		somaJanela += energia
		contadorJanela++
		if contadorJanela == taxa || q == quadros-1 {
			janelas = append(janelas, arred2(dbfs(math.Sqrt(somaJanela/float64(contadorJanela)))))
			somaJanela, contadorJanela = 0, 0
		}
	}
	rms := math.Sqrt(somaQuadrados / float64(quadros))
	ganho := -16 - dbfs(rms)
	// nunca sugerir ganho que estoure o pico (teto de -1 dBFS)
	if teto := -1 - dbfs(pico); ganho > teto {
		ganho = teto
	}
	return Loudness{
		Amostras: quadros, Canais: canais, TaxaHz: taxa,
		DuracaoSeg:    arred2(float64(quadros) / float64(taxa)),
		RMSdBFS:       arred2(dbfs(rms)),
		PicoDBFS:      arred2(dbfs(pico)),
		JanelasRMS:    janelas,
		GanhoSugerido: arred2(ganho),
	}, nil
}

func arred2(v float64) float64 {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return v
	}
	return math.Round(v*100) / 100
}

// GerarWAVDemo cria o WAV sintético determinístico da demo: 3 segundos
// mono 44,1 kHz 16 bits — 1 s de seno 220 Hz a 0,5, 1 s a 0,25, 1 s de
// silêncio. RMS/picos são calculáveis à mão e conferidos nos testes.
func GerarWAVDemo() []byte {
	const taxa = 44100
	quadros := taxa * 3
	var buf bytes.Buffer
	dados := make([]byte, 0, quadros*2)
	for i := 0; i < quadros; i++ {
		seg := i / taxa
		amp := []float64{0.5, 0.25, 0}[seg]
		v := amp * math.Sin(2*math.Pi*220*float64(i)/taxa)
		amostra := int16(math.Round(v * 32767))
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], uint16(amostra))
		dados = append(dados, b[:]...)
	}
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+len(dados)))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))      // PCM
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))      // mono
	_ = binary.Write(&buf, binary.LittleEndian, uint32(taxa))   // taxa
	_ = binary.Write(&buf, binary.LittleEndian, uint32(taxa*2)) // bytes/s
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))      // alinhamento
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))     // bits
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(dados)))
	buf.Write(dados)
	return buf.Bytes()
}
