# ARA 608 — Publicador Multicanal

![Demonstração do prelo distribuindo a folha nas bancas](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" width="96" height="96" alt="Logo do ARA 608: cilindro de prelo, folha e bancas de jornal">
</p>

> **Uma folha no prelo, todas as bancas na calçada.**

O ARA 608 pega **um conteúdo só** e compõe a versão certa para cada rede —
X, Bluesky, Mastodon, Instagram, LinkedIn e blog/newsletter — respeitando o
limite de caracteres, o teto de hashtags, o texto alternativo da imagem e o
agendamento de cada canal. Tudo roda **na sua máquina**: sem nuvem, sem conta,
sem dependência externa (Go, só biblioteca padrão). O plano de publicação é um
**dry-run local rotulado como simulação**; envio de verdade só acontece se
você mandar, com a URL que você indicar.

![O prelo e as seis bancas com os contadores da demo](assets/print.png)

## O que ele faz

- **Perfis locais de canais** — limites e regras conhecidos, sem consultar rede alguma:

  | Canal | Limite (caracteres) | Hashtags (máx.) | Thread |
  |---|---:|---:|---|
  | X | 280 | 3 | sim |
  | Bluesky | 300 | 4 | sim |
  | Mastodon | 500 | 5 | sim |
  | Instagram | 2200 | 30 | não |
  | LinkedIn | 3000 | 5 | não |
  | Blog / Newsletter | 10000 | 10 | não |

- **Adaptação determinística** — a mesma folha sempre gera a mesma tiragem:
  - texto que não cabe em canal com thread vira **thread numerada `1/n`**,
    quebrada por palavras, cada parte dentro do limite;
  - em canal sem thread, **truncamento inteligente**: corta na última frase
    completa (se ela passa de 60% do orçamento) ou na última palavra, com `…`;
  - **hashtags normalizadas** (limpa pontuação, deduplica sem diferenciar
    caixa, prefixa `#`) e cortadas no teto de cada canal, com aviso;
  - **link carimbado com UTM por canal** (`utm_source`, `utm_medium`,
    `utm_campaign=ara608`, preservando uma campanha que você já tenha posto),
    para saber de qual banca veio cada visita.
- **Validação da folha** — texto vazio, link que não é http(s), imagem sem
  `alt`, alt acima de 1000 caracteres e agendamento fora do formato RFC3339
  ou no passado viram erro/aviso nomeado antes de “imprimir”.
- **Plano de publicação (simulação)** — roteiro escalonado de 5 em 5 minutos a
  partir do agendamento, sempre rotulado: *SIMULAÇÃO LOCAL (dry-run): nenhum
  conteúdo foi enviado a rede alguma.*
- **Envio real só sob comando explícito** — `enviar --url URL --canal ID` faz
  um POST JSON para o destino que **você** indicar (um webhook seu, por
  exemplo). O token, se houver, vem da variável de ambiente `ARA608_TOKEN`,
  vai só no cabeçalho `Authorization` e aparece na saída sempre mascarado
  (`••••1234`). Demo, testes e CI nunca usam a rede.

A contagem é em caracteres (runas Unicode) e o link conta inteiro — é a
contagem conservadora: se coube aqui, cabe na rede.

## Exemplo real (valores conferidos da demo)

A folha de [`exemplo/conteudo.json`](exemplo/conteudo.json) tem **564
caracteres**, 6 hashtags, link, imagem com alt de 103 caracteres e
agendamento para `2026-12-16T09:00:00-03:00`. Rodando `./bin/ara608 demo`:

```
Folha original: 564 caracteres, 6 hashtags, link https://exemplo.com.br/boletim/edicao-42

== Banca X (limite 280) — thread, 3 parte(s), caracteres [280 276 152]
   hashtags: #FerramentasLocais #publicacao #ARA
   link carimbado: https://exemplo.com.br/boletim/edicao-42?utm_campaign=ara608&utm_medium=social&utm_source=x
   aviso: 3 hashtags excedentes descartadas (máx. 3 no X)
== Banca Bluesky (limite 300) — thread, 3 parte(s), caracteres [299 276 148]
== Banca Mastodon (limite 500) — thread, 2 parte(s), caracteres [498 232]
== Banca Instagram (limite 2200) — pronto, 1 parte(s), caracteres [732]
== Banca LinkedIn (limite 3000) — pronto, 1 parte(s), caracteres [719]
== Banca Blog / Newsletter (limite 10000) — pronto, 1 parte(s), caracteres [725]

Validação da folha: sem problemas

Plano de publicação — SIMULAÇÃO LOCAL (dry-run): nenhum conteúdo foi enviado a rede alguma.
  X                  2026-12-16T09:00:00-03:00 · 3 parte(s) · thread
  Bluesky            2026-12-16T09:05:00-03:00 · 3 parte(s) · thread
  Mastodon           2026-12-16T09:10:00-03:00 · 2 parte(s) · thread
  Instagram          2026-12-16T09:15:00-03:00 · 1 parte(s) · pronto
  LinkedIn           2026-12-16T09:20:00-03:00 · 1 parte(s) · pronto
  Blog / Newsletter  2026-12-16T09:25:00-03:00 · 1 parte(s) · pronto
```

Ou seja: a mesma folha vira thread de 3 no X e no Bluesky, thread de 2 no
Mastodon e peça única nas outras bancas — sem copiar e colar seis vezes.

![Tiragem por banca: maior parte composta × limite do canal](assets/grafico.svg)

O gráfico acima é gerado pelo próprio código (`./bin/ara608 grafico`),
byte a byte determinístico.

## Como rodar

Requer Go 1.22+. O lançador compila na primeira chamada:

```sh
./bin/ara608 demo                    # tiragem de exemplo (offline)
./bin/ara608 canais                  # perfis locais dos canais
./bin/ara608 adaptar                 # compõe exemplo/conteudo.json p/ cada banca
./bin/ara608 adaptar meu-post.json   # compõe o seu conteúdo (JSON)
cat meu-post.json | ./bin/ara608 adaptar -   # ou pela entrada padrão
./bin/ara608 validar meu-post.json   # confere texto, link, alt, agendamento
./bin/ara608 plano meu-post.json     # plano dry-run (simulação local)
./bin/ara608 grafico                 # regenera assets/grafico.svg
./bin/ara608 serve                   # prelo web em http://127.0.0.1:6080
./bin/ara608 --help
./bin/ara608 --version
```

O conteúdo é um JSON simples:

```json
{
  "texto": "O texto da folha…",
  "link": "https://exemplo.com.br/post",
  "hashtags": ["#FerramentasLocais", "publicacao"],
  "tem_imagem": true,
  "alt_imagem": "Descrição da imagem para leitores de tela.",
  "agendamento": "2026-12-16T09:00:00-03:00"
}
```

### Envio real (opcional, explícito)

```sh
ARA608_TOKEN='…' ./bin/ara608 enviar --url https://seu-webhook.exemplo/publicar --canal x meu-post.json
```

Isso faz um POST JSON (`{"canal": "x", "partes": [...], "link": "..."}`) para
a URL indicada, com `Authorization: Bearer …` se houver token na env. A saída
mostra o token só mascarado (`••••1234`). Sem `--url`, nada é enviado — não
existe destino padrão, conta embutida nem conexão “viva” fingida.

## Interface web — o prelo

`./bin/ara608 serve` abre em **http://127.0.0.1:6080** (só localhost) um prelo
tipográfico: cilindro de ferro com manivela, a folha única de papel-jornal à
esquerda (texto, link, hashtags, alt, agendamento) e as seis bancas de
calçada à direita, cada uma com toldo listrado, pilha de folhas, contador
mecânico `usado / limite` e carimbo de status (`pronto`, `thread`,
`truncado`). Apertar **“Rodar o prelo”** gira a manivela e recompõe todas as
bancas pela API local, com o roteiro de distribuição (simulação) embaixo.
Sem CDN, sem fonte externa: HTML/CSS/JS inline servidos pelo próprio binário.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /` | a página do prelo |
| `GET /api/health` | `{"status":"ok","agente":"ara608",…}` |
| `GET /api/canais` | perfis locais dos canais |
| `GET /api/demo` | conteúdo de exemplo, adaptações, validação e plano |
| `POST /api/adaptar` | `{"conteudo": {...}, "canais": ["x","blog"]}` → adaptações, problemas e plano (simulação) |

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico byte a byte + demo
make assets  # regenera print.png/demo.gif (tools/make_assets.py, PIL)
```

São 17 testes, todos offline e determinísticos: perfis dos canais, valores
conferidos da demo (564 → X `[280 276 152]`, Instagram 732, blog 725…),
thread numerada dentro do limite, truncamento por frase, hashtags, UTM por
canal, validação (alt/agendamento/link), plano escalonado rotulado como
simulação, máscara de segredo, envio apenas para servidor local de teste
(`httptest`), gráfico determinístico e servidor (health, página, API).

## Privacidade

Local e privado por construção: demo, adaptação, validação, plano e interface
web nunca usam a rede nem gravam seu conteúdo em disco. A única saída de rede
possível é o comando `enviar` com a URL que você mesmo indicar. Segredos só
existem na sua variável de ambiente e só aparecem mascarados.

## Licença

[MIT](LICENSE) — Copyright (c) 2026 allyxzs.

---

Família ARA · agente 608 · Automação & Integrações. Um conteúdo, todas as redes.
