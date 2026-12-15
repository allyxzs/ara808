package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha a linha de blocos do episódio da demo: cada bloco
// é um cartucho proporcional à duração, com início e tempo. Gerado
// pelo próprio código, determinístico byte a byte.
func graficoSVG() string {
	ep := EpisodioDemo()
	total := ep.DuracaoTotalSeg()
	const L, A = 820, 300
	const margem, largura = 40, 740
	cores := []string{"#e4572e", "#f2a03d", "#2e86ab", "#5bc0a7", "#8e5ea2"}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", L, A, L, A)
	b.WriteString(`<rect width="820" height="300" fill="#17120e"/>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="42" font-family="Georgia,serif" font-size="24" fill="#ffe9c4">%s %d — %s</text>`+"\n",
		html.EscapeString(ep.Programa), ep.Numero, html.EscapeString(ep.Titulo))
	fmt.Fprintf(&b, `<text x="40" y="68" font-family="monospace" font-size="14" fill="#d8c9a8">linha de blocos da pauta · duração total %s (%d s)</text>`+"\n",
		FormatarTempo(total), total)
	acum := 0
	for i, bloco := range ep.Blocos {
		x := margem + largura*acum/total
		w := largura * bloco.DuracaoSeg / total
		if w < 3 {
			w = 3
		}
		cor := cores[i%len(cores)]
		fmt.Fprintf(&b, `<rect x="%d" y="110" width="%d" height="86" rx="6" fill="%s"/>`+"\n", x, w, cor)
		fmt.Fprintf(&b, `<text x="%d" y="104" font-family="monospace" font-size="13" fill="#ffe9c4">%s</text>`+"\n", x, FormatarTempo(acum))
		rotulo := bloco.Titulo
		if len([]rune(rotulo)) > 22 {
			rotulo = string([]rune(rotulo)[:21]) + "…"
		}
		fmt.Fprintf(&b, `<text x="%d" y="222" font-family="sans-serif" font-size="13" fill="#f3e5c8">%s</text>`+"\n", x, html.EscapeString(rotulo))
		fmt.Fprintf(&b, `<text x="%d" y="242" font-family="monospace" font-size="12" fill="#b8a888">%s · %s</text>`+"\n",
			x, bloco.Tipo, FormatarTempo(bloco.DuracaoSeg))
		acum += bloco.DuracaoSeg
	}
	fmt.Fprintf(&b, `<text x="%d" y="104" font-family="monospace" font-size="13" fill="#ffe9c4" text-anchor="end">%s</text>`+"\n",
		margem+largura, FormatarTempo(total))
	b.WriteString(`<text x="40" y="282" font-family="monospace" font-size="12" fill="#8a7a5c">ARA 808 · Podcasts — gráfico gerado pelo próprio código (comando grafico)</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
