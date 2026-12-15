package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCanaisPerfis(t *testing.T) {
	esperado := map[string]int{"x": 280, "bluesky": 300, "mastodon": 500,
		"instagram": 2200, "linkedin": 3000, "blog": 10000}
	if len(Canais()) != 6 {
		t.Fatalf("esperava 6 canais, veio %d", len(Canais()))
	}
	for _, c := range Canais() {
		if esperado[c.ID] != c.Limite {
			t.Errorf("%s: limite %d, esperado %d", c.ID, c.Limite, esperado[c.ID])
		}
	}
}

func TestDemoValoresConferidos(t *testing.T) {
	c := conteudoExemplo()
	if runas(c.Texto) != 564 {
		t.Fatalf("folha com %d caracteres, esperado 564", runas(c.Texto))
	}
	ads, err := AdaptarTodos(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	esperado := []struct {
		canal  string
		status string
		chars  []int
	}{
		{"x", "thread", []int{280, 276, 152}},
		{"bluesky", "thread", []int{299, 276, 148}},
		{"mastodon", "thread", []int{498, 232}},
		{"instagram", "pronto", []int{732}},
		{"linkedin", "pronto", []int{719}},
		{"blog", "pronto", []int{725}},
	}
	for i, e := range esperado {
		ad := ads[i]
		if ad.Canal != e.canal || ad.Status != e.status {
			t.Errorf("banca %d: %s/%s, esperado %s/%s", i, ad.Canal, ad.Status, e.canal, e.status)
		}
		if len(ad.Caracteres) != len(e.chars) {
			t.Fatalf("%s: %v caracteres, esperado %v", e.canal, ad.Caracteres, e.chars)
		}
		for j, n := range ad.Caracteres {
			if n != e.chars[j] || n > ad.Limite {
				t.Errorf("%s parte %d: %d caracteres (esperado %d, limite %d)", e.canal, j, n, e.chars[j], ad.Limite)
			}
		}
	}
	if !strings.HasSuffix(ads[0].Partes[2], "(3/3)") {
		t.Errorf("thread do X sem numeração final: %q", ads[0].Partes[2])
	}
	if len(Validar(c, agoraDemo)) != 0 {
		t.Errorf("exemplo deveria validar sem problemas: %v", Validar(c, agoraDemo))
	}
}

func TestThreadRespeitaLimiteENumera(t *testing.T) {
	c := Conteudo{Texto: strings.Repeat("palavra comprida de jornal ", 60)}
	ad := Adaptar(c, Canais()[0])
	if len(ad.Partes) < 2 {
		t.Fatalf("esperava thread, veio %d parte(s)", len(ad.Partes))
	}
	for i, p := range ad.Partes {
		if runas(p) > 280 {
			t.Errorf("parte %d estourou: %d", i, runas(p))
		}
		sufixo := "(" + itoa(i+1) + "/" + itoa(len(ad.Partes)) + ")"
		if !strings.HasSuffix(p, sufixo) {
			t.Errorf("parte %d sem sufixo %s: …%q", i, sufixo, p[len(p)-12:])
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	d := ""
	for n > 0 {
		d = string(rune('0'+n%10)) + d
		n /= 10
	}
	return d
}

func TestTruncamentoPorFrase(t *testing.T) {
	frase := "Esta é uma frase completa do boletim semanal. "
	c := Conteudo{Texto: strings.Repeat(frase, 80), Link: "https://exemplo.com.br/x"}
	ig, _ := canalPorID("instagram")
	ad := Adaptar(c, ig)
	if ad.Status != "truncado" || len(ad.Partes) != 1 {
		t.Fatalf("status %s, partes %d", ad.Status, len(ad.Partes))
	}
	if runas(ad.Partes[0]) > 2200 {
		t.Errorf("truncado estourou o limite: %d", runas(ad.Partes[0]))
	}
	if !strings.Contains(ad.Partes[0], ".…\nhttps://") {
		t.Errorf("corte deveria ser por frase com reticência antes do link: …%q", ad.Partes[0][len(ad.Partes[0])-120:])
	}
}

func TestHashtagsNormalizaELimita(t *testing.T) {
	got := NormalizarHashtags([]string{"#ARA", "ara", " ferramentas locais! ", "#", "boletim"})
	esperado := []string{"#ARA", "#ferramentaslocais", "#boletim"}
	if strings.Join(got, " ") != strings.Join(esperado, " ") {
		t.Errorf("hashtags %v, esperado %v", got, esperado)
	}
	c := Conteudo{Texto: "oi", Hashtags: []string{"a", "b", "c", "d", "e"}}
	ad := Adaptar(c, Canais()[0]) // X: máx. 3
	if len(ad.HashtagsUsadas) != 3 || len(ad.Avisos) == 0 {
		t.Errorf("X deveria usar 3 hashtags com aviso: %v %v", ad.HashtagsUsadas, ad.Avisos)
	}
}

func TestUTMPorCanal(t *testing.T) {
	x, _ := canalPorID("x")
	blog, _ := canalPorID("blog")
	if got := LinkComUTM("https://exemplo.com.br/p?origem=qr", x); got != "https://exemplo.com.br/p?origem=qr&utm_campaign=ara608&utm_medium=social&utm_source=x" {
		t.Errorf("UTM X: %s", got)
	}
	if got := LinkComUTM("https://exemplo.com.br/p?utm_campaign=lancamento", blog); !strings.Contains(got, "utm_campaign=lancamento") || !strings.Contains(got, "utm_medium=blog") {
		t.Errorf("UTM blog deveria preservar campanha: %s", got)
	}
	if LinkComUTM("", x) != "" {
		t.Error("sem link, sem UTM")
	}
}

func TestValidacao(t *testing.T) {
	agora := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	casos := []struct {
		nome  string
		c     Conteudo
		campo string
	}{
		{"vazio", Conteudo{}, "texto"},
		{"link ruim", Conteudo{Texto: "oi", Link: "ftp://x"}, "link"},
		{"sem alt", Conteudo{Texto: "oi", TemImagem: true}, "alt_imagem"},
		{"passado", Conteudo{Texto: "oi", Agendamento: "2026-12-01T09:00:00Z"}, "agendamento"},
		{"formato", Conteudo{Texto: "oi", Agendamento: "amanhã cedo"}, "agendamento"},
	}
	for _, caso := range casos {
		ps := Validar(caso.c, agora)
		achou := false
		for _, p := range ps {
			if p.Campo == caso.campo && p.Nivel == "erro" {
				achou = true
			}
		}
		if !achou {
			t.Errorf("%s: esperava erro em %s, veio %v", caso.nome, caso.campo, ps)
		}
	}
}

func TestPlanoSimulacaoEscalonado(t *testing.T) {
	c := conteudoExemplo()
	ads, _ := AdaptarTodos(c, nil)
	plano := MontarPlano(c, ads)
	if !plano.Simulacao || !strings.Contains(plano.Nota, "SIMULAÇÃO") {
		t.Errorf("plano deve se rotular simulação: %+v", plano)
	}
	if plano.Itens[0].Horario != "2026-12-16T09:00:00-03:00" || plano.Itens[5].Horario != "2026-12-16T09:25:00-03:00" {
		t.Errorf("escalonamento errado: %s … %s", plano.Itens[0].Horario, plano.Itens[5].Horario)
	}
	semAgenda := MontarPlano(Conteudo{Texto: "oi"}, ads[:2])
	if semAgenda.Itens[1].Horario != "imediato +5 min" {
		t.Errorf("sem agendamento: %s", semAgenda.Itens[1].Horario)
	}
}

func TestMascararSegredo(t *testing.T) {
	if MascararSegredo(strings.Repeat("s", 10)+"1234") != "••••1234" {
		t.Errorf("máscara: %s", MascararSegredo(strings.Repeat("s", 10)+"1234"))
	}
	if MascararSegredo("abc") != "••••" || MascararSegredo("") != "••••" {
		t.Error("segredo curto deve virar só ••••")
	}
}

func TestEnviarSomenteDestinoExplicitoLocal(t *testing.T) {
	var auth, corpo string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		b := make([]byte, 4096)
		n, _ := r.Body.Read(b)
		corpo = string(b[:n])
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	ads, _ := AdaptarTodos(Conteudo{Texto: "folha de teste"}, []string{"x"})
	tokenTeste := strings.Repeat("t", 12) + "9876" // fictício, só p/ o servidor local de teste
	status, err := Enviar(srv.URL, tokenTeste, ads[0], srv.Client())
	if err != nil || status != http.StatusCreated {
		t.Fatalf("envio local: status %d err %v", status, err)
	}
	if auth != "Bearer "+tokenTeste {
		t.Errorf("cabeçalho de autorização não chegou ao destino de teste")
	}
	if !strings.Contains(corpo, "folha de teste") || strings.Contains(corpo, tokenTeste) {
		t.Errorf("corpo não deve conter o token: %s", corpo)
	}
}

func TestCanalDesconhecido(t *testing.T) {
	if _, err := AdaptarTodos(Conteudo{Texto: "oi"}, []string{"orkut"}); err == nil {
		t.Error("canal desconhecido deveria dar erro")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Error("grafico.svg deve ser byte a byte determinístico")
	}
	for _, trecho := range []string{"Tiragem por banca", "280/280", "732/2200", "folha de 564 caracteres"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestDemoTexto(t *testing.T) {
	demo := rodarDemo()
	for _, trecho := range []string{"564 caracteres", "thread, 3 parte(s)", "SIMULAÇÃO LOCAL",
		"2026-12-16T09:25:00-03:00", "Validação da folha: sem problemas"} {
		if !strings.Contains(demo, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
	if rodarDemo() != demo {
		t.Error("demo deve ser determinística")
	}
}
