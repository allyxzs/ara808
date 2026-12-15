package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

// Servidor da cabine: só 127.0.0.1, sem log de requisições,
// Cache-Control: no-store em tudo.

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/saude", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/feed", apiFeed)
	mux.HandleFunc("/api/capitulos", apiCapitulos)
	mux.HandleFunc("/api/pauta", apiPauta)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 808 — cabine no ar em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga a placa)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func soMetodo(w http.ResponseWriter, r *http.Request, metodo string) bool {
	if r.Method != metodo {
		w.Header().Set("Allow", metodo)
		erroJSON(w, http.StatusMethodNotAllowed, "use "+metodo+" nesta rota")
		return false
	}
	return true
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta cabine")
		return
	}
	if !soMetodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !soMetodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "agente": "ara808", "nome": "Podcasts", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !soMetodo(w, r, http.MethodGet) {
		return
	}
	ep := EpisodioDemo()
	loud, _ := AnalisarWAV(GerarWAVDemo())
	// -Inf não vira JSON: janelas silenciosas viram null via ponteiros
	janelas := make([]*float64, len(loud.JanelasRMS))
	for i, j := range loud.JanelasRMS {
		if !math.IsInf(j, 0) {
			v := j
			janelas[i] = &v
		}
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"episodio": ep, "duracao_total_seg": ep.DuracaoTotalSeg(),
		"duracao":   FormatarTempo(ep.DuracaoTotalSeg()),
		"capitulos": ep.Capitulos(), "marcas": ep.MarcasDescricao(),
		"abertura": ep.RoteiroAbertura(), "fechamento": ep.RoteiroFechamento(),
		"loudness": map[string]any{
			"rms_dbfs": loud.RMSdBFS, "pico_dbfs": loud.PicoDBFS,
			"ganho_sugerido_db": loud.GanhoSugerido, "janelas_rms_dbfs": janelas,
		},
	})
}

func apiFeed(w http.ResponseWriter, r *http.Request) {
	if !soMetodo(w, r, http.MethodGet) {
		return
	}
	feed, err := FeedDemo()
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write(feed)
}

func apiCapitulos(w http.ResponseWriter, r *http.Request) {
	if !soMetodo(w, r, http.MethodGet) {
		return
	}
	caps, err := EpisodioDemo().CapitulosJSON()
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json+chapters; charset=utf-8")
	_, _ = w.Write(caps)
}

// apiPauta recebe um episódio em JSON e devolve duração, capítulos,
// marcas e show notes calculados localmente.
func apiPauta(w http.ResponseWriter, r *http.Request) {
	if !soMetodo(w, r, http.MethodPost) {
		return
	}
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo")
		return
	}
	var ep Episodio
	if err := json.Unmarshal(corpo, &ep); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	if err := ep.validar(); err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	capsJSON, _ := ep.CapitulosJSON()
	var capsDoc any
	_ = json.Unmarshal(capsJSON, &capsDoc)
	escreverJSON(w, http.StatusOK, map[string]any{
		"duracao_total_seg": ep.DuracaoTotalSeg(),
		"duracao":           FormatarTempo(ep.DuracaoTotalSeg()),
		"capitulos":         capsDoc,
		"marcas":            ep.MarcasDescricao(),
		"show_notes":        ep.ShowNotes(),
		"abertura":          ep.RoteiroAbertura(),
		"fechamento":        ep.RoteiroFechamento(),
	})
}
