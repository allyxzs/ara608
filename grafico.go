package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha, pelo próprio código, a tiragem da demo: para cada
// banca, a maior parte composta contra o limite do canal. Determinístico.
func graficoSVG() string {
	c := conteudoExemplo()
	ads, _ := AdaptarTodos(c, nil)
	const (
		largura  = 820
		altura   = 460
		esquerda = 150
		direita  = 90
		topo     = 86
		passo    = 54
	)
	area := largura - esquerda - direita
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f3ead8"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="792" height="432" fill="none" stroke="#2b2118" stroke-width="3"/>` + "\n")
	b.WriteString(`<rect x="22" y="22" width="776" height="416" fill="none" stroke="#2b2118" stroke-width="1"/>` + "\n")
	b.WriteString(`<text x="410" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="26" font-weight="bold" fill="#2b2118">ARA 608 · Tiragem por banca</text>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="74" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#5a4a36">maior parte composta × limite do canal · folha de %d caracteres</text>`+"\n", runas(c.Texto))
	cores := []string{"#8c3b1f", "#1f5c6e", "#5b4a8c", "#a03a5e", "#24507e", "#4a6b2a"}
	for i, ad := range ads {
		y := topo + i*passo
		maior := 0
		for _, n := range ad.Caracteres {
			if n > maior {
				maior = n
			}
		}
		// escala logarítmica suave p/ blog não esmagar o X: raiz quadrada
		frac := sqrt(float64(maior)) / sqrt(float64(ad.Limite))
		barra := int(frac * float64(area))
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" font-family="Georgia,serif" font-size="15" fill="#2b2118">%s</text>`+"\n", esquerda-12, y+18, ad.Nome)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="24" fill="#e2d5ba" stroke="#2b2118"/>`+"\n", esquerda, y, area)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="24" fill="%s"/>`+"\n", esquerda, y, barra, cores[i%len(cores)])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="13" fill="#2b2118">%d/%d · %d parte(s)</text>`+"\n",
			esquerda+area+10, y+17, maior, ad.Limite, len(ad.Partes))
	}
	b.WriteString(`<text x="410" y="432" text-anchor="middle" font-family="Georgia,serif" font-size="12" font-style="italic" fill="#5a4a36">simulação local — nenhum conteúdo foi enviado</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func sqrt(x float64) float64 {
	// Newton, sem depender de math só para isto (determinístico).
	if x <= 0 {
		return 0
	}
	g := x
	for i := 0; i < 40; i++ {
		g = (g + x/g) / 2
	}
	return g
}
