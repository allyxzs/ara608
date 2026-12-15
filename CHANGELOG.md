# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 608 — Publicador Multicanal: uma folha, todas as bancas.
- Perfis locais de X (280), Bluesky (300), Mastodon (500), Instagram (2200),
  LinkedIn (3000) e blog/newsletter (10000), com limite de hashtags por canal.
- Adaptação determinística: thread numerada 1/n, truncamento por frase/palavra,
  hashtags normalizadas e UTM por canal no link.
- Validação de texto, link, alt de imagem e agendamento (RFC3339).
- Plano de publicação dry-run rotulado como simulação local, escalonado de
  5 em 5 minutos; envio real só com `enviar --url` explícita e token via
  `ARA608_TOKEN`, sempre mascarado na saída.
- Interface web-objeto: prelo tipográfico com cilindro, manivela, folha única
  e seis bancas de jornal com toldo, contador e carimbo (127.0.0.1:6080).
- CLI `demo`/`canais`/`adaptar`/`validar`/`plano`/`enviar`/`grafico`/`serve`,
  API JSON local, gráfico SVG gerado pelo próprio código e testes offline.
