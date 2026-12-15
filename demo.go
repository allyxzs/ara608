package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

//go:embed exemplo/conteudo.json
var exemploJSON []byte

func conteudoExemplo() Conteudo {
	var c Conteudo
	if err := json.Unmarshal(exemploJSON, &c); err != nil {
		panic(err)
	}
	return c
}

// agoraDemo é fixo: a demo é determinística e 100% offline.
var agoraDemo = time.Date(2026, 12, 15, 8, 0, 0, 0, time.FixedZone("-03", -3*60*60))

func rodarDemo() string {
	c := conteudoExemplo()
	ads, _ := AdaptarTodos(c, nil)
	problemas := Validar(c, agoraDemo)
	plano := MontarPlano(c, ads)

	var b strings.Builder
	b.WriteString("ARA 608 — Publicador Multicanal · demo (offline, determinística)\n")
	b.WriteString("Uma folha no prelo, seis bancas na calçada. SIMULAÇÃO LOCAL: nada é enviado.\n\n")
	fmt.Fprintf(&b, "Folha original: %d caracteres, %d hashtags, link %s\n",
		runas(c.Texto), len(NormalizarHashtags(c.Hashtags)), c.Link)
	fmt.Fprintf(&b, "Agendamento: %s · alt da imagem: %d caracteres\n\n", c.Agendamento, runas(c.AltImagem))

	for _, ad := range ads {
		fmt.Fprintf(&b, "== Banca %s (limite %d) — %s, %d parte(s), caracteres %v\n",
			ad.Nome, ad.Limite, ad.Status, len(ad.Partes), ad.Caracteres)
		fmt.Fprintf(&b, "   hashtags: %s\n", strings.Join(ad.HashtagsUsadas, " "))
		fmt.Fprintf(&b, "   link carimbado: %s\n", ad.LinkFinal)
		for _, aviso := range ad.Avisos {
			fmt.Fprintf(&b, "   aviso: %s\n", aviso)
		}
		previa := []rune(ad.Partes[0])
		if len(previa) > 90 {
			previa = previa[:90]
		}
		fmt.Fprintf(&b, "   primeira parte: %s…\n", string(previa))
	}
	b.WriteString("\nValidação da folha: ")
	if len(problemas) == 0 {
		b.WriteString("sem problemas\n")
	} else {
		b.WriteString("\n")
		for _, p := range problemas {
			fmt.Fprintf(&b, "  [%s] %s: %s\n", p.Nivel, p.Campo, p.Mensagem)
		}
	}
	b.WriteString("\nPlano de publicação — " + plano.Nota + "\n")
	for _, item := range plano.Itens {
		fmt.Fprintf(&b, "  %-18s %s · %d parte(s) · %s\n", item.Nome, item.Horario, item.Partes, item.Status)
	}
	return b.String()
}
