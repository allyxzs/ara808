# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 808 — Podcasts (Go, só biblioteca padrão), da
  família 8xx Criação & Mídia: pauta, gravação, edição e publicação
  de episódios, 100% local.
- Pauta com blocos tipados e tempos estimados; capítulos Podcasting
  2.0 em JSON e marcas de tempo para a descrição.
- Feed RSS de podcast válido (RSS 2.0 + tags iTunes + podcast:chapters),
  show notes em Markdown e roteiros de abertura/fechamento por modelo,
  com estimativa de tempo de fala a 150 palavras/minuto.
- Loudness aproximado de WAV PCM (8/16/24/32 bits): RMS geral e por
  segundo, pico em dBFS e ganho sugerido para ~-16 LUFS com teto de
  pico em -1 dBFS (aproximação por RMS, sem ponderação K).
- Cabine de rádio web em `127.0.0.1:8080`: microfone com pop filter,
  relógio de estúdio, placa NO AR, VU animado e cartucheiras com os
  blocos da pauta; API JSON com health/demo/feed/capitulos/pauta.
- CLI `demo` (determinística), `pauta`, `capitulos`, `feed`, `notas`,
  `loudness`, `serve`, `grafico`, `--version` e `--help`; gráfico SVG
  da linha de blocos gerado pelo próprio código.
