package main

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Conteudo é a folha única que entra no prelo.
type Conteudo struct {
	Texto       string   `json:"texto"`
	Link        string   `json:"link,omitempty"`
	Hashtags    []string `json:"hashtags,omitempty"`
	TemImagem   bool     `json:"tem_imagem,omitempty"`
	AltImagem   string   `json:"alt_imagem,omitempty"`
	Agendamento string   `json:"agendamento,omitempty"` // RFC3339, opcional
}

// Canal é um perfil local de rede: limite e regras conhecidos, sem rede.
type Canal struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Limite      int    `json:"limite_caracteres"`
	MaxHashtags int    `json:"max_hashtags"`
	Thread      bool   `json:"aceita_thread"`
	MeioUTM     string `json:"-"`
}

// Canais devolve os perfis locais, na ordem das bancas.
func Canais() []Canal {
	return []Canal{
		{ID: "x", Nome: "X", Limite: 280, MaxHashtags: 3, Thread: true, MeioUTM: "social"},
		{ID: "bluesky", Nome: "Bluesky", Limite: 300, MaxHashtags: 4, Thread: true, MeioUTM: "social"},
		{ID: "mastodon", Nome: "Mastodon", Limite: 500, MaxHashtags: 5, Thread: true, MeioUTM: "social"},
		{ID: "instagram", Nome: "Instagram", Limite: 2200, MaxHashtags: 30, Thread: false, MeioUTM: "social"},
		{ID: "linkedin", Nome: "LinkedIn", Limite: 3000, MaxHashtags: 5, Thread: false, MeioUTM: "social"},
		{ID: "blog", Nome: "Blog / Newsletter", Limite: 10000, MaxHashtags: 10, Thread: false, MeioUTM: "blog"},
	}
}

func canalPorID(id string) (Canal, bool) {
	for _, c := range Canais() {
		if c.ID == strings.ToLower(strings.TrimSpace(id)) {
			return c, true
		}
	}
	return Canal{}, false
}

// Adaptacao é a folha já composta para uma banca.
type Adaptacao struct {
	Canal          string   `json:"canal"`
	Nome           string   `json:"nome"`
	Limite         int      `json:"limite_caracteres"`
	Partes         []string `json:"partes"`
	Caracteres     []int    `json:"caracteres_por_parte"`
	HashtagsUsadas []string `json:"hashtags_usadas"`
	LinkFinal      string   `json:"link_final,omitempty"`
	Avisos         []string `json:"avisos,omitempty"`
	Status         string   `json:"status"` // pronto | thread | truncado
}

// Problema de validação.
type Problema struct {
	Nivel    string `json:"nivel"` // erro | aviso
	Campo    string `json:"campo"`
	Mensagem string `json:"mensagem"`
}

func runas(s string) int { return utf8.RuneCountInString(s) }

// NormalizarHashtags limpa, deduplica (sem diferenciar caixa) e prefixa #.
func NormalizarHashtags(brutas []string) []string {
	vistas := map[string]bool{}
	var saida []string
	for _, b := range brutas {
		limpa := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
				return r
			}
			return -1
		}, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(b), "#")))
		if limpa == "" {
			continue
		}
		chave := strings.ToLower(limpa)
		if vistas[chave] {
			continue
		}
		vistas[chave] = true
		saida = append(saida, "#"+limpa)
	}
	return saida
}

// LinkComUTM carimba o link com UTM do canal (determinístico, query ordenada).
func LinkComUTM(link string, canal Canal) string {
	if strings.TrimSpace(link) == "" {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Host == "" {
		return strings.TrimSpace(link)
	}
	q := u.Query()
	q.Set("utm_source", canal.ID)
	q.Set("utm_medium", canal.MeioUTM)
	if q.Get("utm_campaign") == "" {
		q.Set("utm_campaign", "ara608")
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// Validar confere a folha antes de imprimir. `agora` é injetável p/ testes.
func Validar(c Conteudo, agora time.Time) []Problema {
	var ps []Problema
	if strings.TrimSpace(c.Texto) == "" {
		ps = append(ps, Problema{"erro", "texto", "texto vazio: nada para publicar"})
	}
	if strings.TrimSpace(c.Link) != "" {
		u, err := url.Parse(strings.TrimSpace(c.Link))
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			ps = append(ps, Problema{"erro", "link", "link deve ser uma URL http(s) válida"})
		}
	}
	if c.TemImagem && strings.TrimSpace(c.AltImagem) == "" {
		ps = append(ps, Problema{"erro", "alt_imagem", "imagem sem texto alternativo (alt): descreva a imagem"})
	}
	if runas(c.AltImagem) > 1000 {
		ps = append(ps, Problema{"aviso", "alt_imagem", fmt.Sprintf("alt com %d caracteres; acima de 1000 algumas redes cortam", runas(c.AltImagem))})
	}
	if strings.TrimSpace(c.Agendamento) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Agendamento))
		if err != nil {
			ps = append(ps, Problema{"erro", "agendamento", "agendamento deve estar em RFC3339 (ex.: 2026-12-16T09:00:00-03:00)"})
		} else if !agora.IsZero() && t.Before(agora) {
			ps = append(ps, Problema{"erro", "agendamento", "agendamento no passado em relação a " + agora.Format(time.RFC3339)})
		}
	}
	for _, h := range c.Hashtags {
		if len(NormalizarHashtags([]string{h})) == 0 {
			ps = append(ps, Problema{"aviso", "hashtags", fmt.Sprintf("hashtag %q inválida e será descartada", h)})
		}
	}
	return ps
}

func temErro(ps []Problema) bool {
	for _, p := range ps {
		if p.Nivel == "erro" {
			return true
		}
	}
	return false
}

// Adaptar compõe o conteúdo para um canal.
func Adaptar(c Conteudo, canal Canal) Adaptacao {
	tags := NormalizarHashtags(c.Hashtags)
	var avisos []string
	if len(tags) > canal.MaxHashtags {
		avisos = append(avisos, fmt.Sprintf("%d hashtags excedentes descartadas (máx. %d no %s)", len(tags)-canal.MaxHashtags, canal.MaxHashtags, canal.Nome))
		tags = tags[:canal.MaxHashtags]
	}
	link := LinkComUTM(c.Link, canal)
	extra := ""
	if link != "" {
		extra += "\n" + link
	}
	if len(tags) > 0 {
		extra += "\n" + strings.Join(tags, " ")
	}
	corpo := strings.Join(strings.Fields(c.Texto), " ")
	ad := Adaptacao{Canal: canal.ID, Nome: canal.Nome, Limite: canal.Limite,
		HashtagsUsadas: tags, LinkFinal: link, Avisos: avisos}

	if runas(corpo+extra) <= canal.Limite {
		ad.Partes = []string{corpo + extra}
		ad.Status = "pronto"
	} else if canal.Thread {
		ad.Partes = dividirThread(corpo, extra, canal.Limite)
		ad.Status = "thread"
		avisos = append(avisos, fmt.Sprintf("texto dividido em thread de %d partes numeradas", len(ad.Partes)))
		ad.Avisos = avisos
	} else {
		ad.Partes = []string{truncar(corpo, extra, canal.Limite)}
		ad.Status = "truncado"
		avisos = append(avisos, "texto truncado no limite do canal (corte por frase/palavra)")
		ad.Avisos = avisos
	}
	for _, p := range ad.Partes {
		ad.Caracteres = append(ad.Caracteres, runas(p))
	}
	return ad
}

// AdaptarTodos adapta para os canais pedidos (vazio = todos, na ordem das bancas).
func AdaptarTodos(c Conteudo, ids []string) ([]Adaptacao, error) {
	var canais []Canal
	if len(ids) == 0 {
		canais = Canais()
	} else {
		for _, id := range ids {
			canal, ok := canalPorID(id)
			if !ok {
				return nil, fmt.Errorf("canal desconhecido: %q (use: x, bluesky, mastodon, instagram, linkedin, blog)", id)
			}
			canais = append(canais, canal)
		}
	}
	saida := make([]Adaptacao, 0, len(canais))
	for _, canal := range canais {
		saida = append(saida, Adaptar(c, canal))
	}
	return saida, nil
}

// dividirThread quebra por palavras em partes numeradas " (i/n)".
// Link e hashtags (extra) viajam como tokens finais da última parte possível.
func dividirThread(corpo, extra string, limite int) []string {
	tokens := strings.Fields(corpo)
	for _, t := range strings.Fields(extra) {
		tokens = append(tokens, t)
	}
	n := 2
	for {
		sufixo := len(fmt.Sprintf(" (%d/%d)", n, n)) // largura máxima do sufixo
		capacidade := limite - sufixo
		var partes []string
		atual := ""
		empurrar := func() {
			if atual != "" {
				partes = append(partes, atual)
				atual = ""
			}
		}
		for _, tok := range tokens {
			for runas(tok) > capacidade { // token gigante: corte duro por runas
				empurrar()
				r := []rune(tok)
				partes = append(partes, string(r[:capacidade]))
				tok = string(r[capacidade:])
			}
			if atual == "" {
				atual = tok
			} else if runas(atual)+1+runas(tok) <= capacidade {
				atual += " " + tok
			} else {
				empurrar()
				atual = tok
			}
		}
		empurrar()
		if len(partes) == n || (len(fmt.Sprintf(" (%d/%d)", len(partes), len(partes))) == sufixo) {
			for i := range partes {
				partes[i] = fmt.Sprintf("%s (%d/%d)", partes[i], i+1, len(partes))
			}
			return partes
		}
		n = len(partes)
	}
}

// truncar corta por frase (se o corte passa de 60% do orçamento) ou palavra.
func truncar(corpo, extra string, limite int) string {
	orcamento := limite - runas(extra) - 1 // 1 para a reticência …
	if orcamento < 1 {
		orcamento = 1
	}
	r := []rune(corpo)
	if len(r) <= orcamento {
		return corpo + extra
	}
	corte := string(r[:orcamento])
	melhor := -1
	for _, sep := range []string{". ", "! ", "? ", "; "} {
		if i := strings.LastIndex(corte, sep); i > melhor {
			melhor = i + 1 // mantém a pontuação
		}
	}
	if melhor >= orcamento*6/10 {
		return strings.TrimSpace(corte[:melhor]) + "…" + extra
	}
	if i := strings.LastIndex(corte, " "); i > 0 {
		corte = corte[:i]
	}
	return strings.TrimSpace(corte) + "…" + extra
}

// ItemPlano é uma linha do plano de publicação (simulação local).
type ItemPlano struct {
	Canal   string `json:"canal"`
	Nome    string `json:"nome"`
	Horario string `json:"horario"`
	Partes  int    `json:"partes"`
	Status  string `json:"status"`
}

// Plano é o dry-run: nada é enviado, só o roteiro das bancas.
type Plano struct {
	Simulacao bool        `json:"simulacao"`
	Nota      string      `json:"nota"`
	Itens     []ItemPlano `json:"itens"`
}

// MontarPlano escalona os canais de 5 em 5 minutos a partir do agendamento
// (ou marca "imediato" quando não há agendamento).
func MontarPlano(c Conteudo, ads []Adaptacao) Plano {
	plano := Plano{Simulacao: true, Nota: "SIMULAÇÃO LOCAL (dry-run): nenhum conteúdo foi enviado a rede alguma."}
	base, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Agendamento))
	for i, ad := range ads {
		horario := fmt.Sprintf("imediato +%d min", i*5)
		if err == nil && strings.TrimSpace(c.Agendamento) != "" {
			horario = base.Add(time.Duration(i*5) * time.Minute).Format(time.RFC3339)
		}
		plano.Itens = append(plano.Itens, ItemPlano{Canal: ad.Canal, Nome: ad.Nome,
			Horario: horario, Partes: len(ad.Partes), Status: ad.Status})
	}
	return plano
}

// MascararSegredo mostra só os 4 últimos caracteres: ••••1234.
func MascararSegredo(s string) string {
	r := []rune(s)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}
