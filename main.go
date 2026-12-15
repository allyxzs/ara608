package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

const versao = "1.0.0"

const ajuda = `ARA 608 — Publicador Multicanal
Uma folha no prelo, todas as bancas na calçada: adapta um conteúdo para
X, Bluesky, Mastodon, Instagram, LinkedIn e blog/newsletter, 100% local.

Uso:
  ara608 demo                  tiragem de exemplo (offline, determinística)
  ara608 canais                perfis locais dos canais (limites e regras)
  ara608 adaptar [arquivo]     compõe o conteúdo (JSON) para cada canal
                               (padrão: exemplo/conteudo.json; "-" lê stdin)
  ara608 validar [arquivo]     confere texto, link, alt e agendamento
  ara608 plano [arquivo]       plano de publicação dry-run (SIMULAÇÃO local)
  ara608 enviar --url URL --canal ID [arquivo]
                               envio REAL, só com --url explícita sua;
                               token (se houver) vem da env ARA608_TOKEN e
                               aparece sempre mascarado (••••1234)
  ara608 grafico [arquivo]     gera o SVG da tiragem (padrão: assets/grafico.svg)
  ara608 serve [porta]         prelo web em http://127.0.0.1:6080 (só local)
  ara608 --version             mostra a versão
  ara608 --help                esta ajuda

Privacidade: demo, adaptação, validação e plano nunca usam a rede.
Nada é enviado sem o comando "enviar" com a URL que você indicar.
`

func lerConteudo(args []string) (Conteudo, error) {
	if len(args) == 0 {
		return conteudoExemplo(), nil
	}
	var dados []byte
	var err error
	if args[0] == "-" {
		dados, err = io.ReadAll(os.Stdin)
	} else {
		dados, err = os.ReadFile(args[0])
	}
	if err != nil {
		return Conteudo{}, err
	}
	var c Conteudo
	if err := json.Unmarshal(dados, &c); err != nil {
		return Conteudo{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return c, nil
}

func imprimirAdaptacoes(ads []Adaptacao) {
	for _, ad := range ads {
		fmt.Printf("== Banca %s (limite %d) — %s, %d parte(s), caracteres %v\n",
			ad.Nome, ad.Limite, ad.Status, len(ad.Partes), ad.Caracteres)
		for i, parte := range ad.Partes {
			fmt.Printf("--- parte %d/%d (%d caracteres)\n%s\n", i+1, len(ad.Partes), ad.Caracteres[i], parte)
		}
		for _, aviso := range ad.Avisos {
			fmt.Printf("aviso: %s\n", aviso)
		}
		fmt.Println()
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	erro := func(err error) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 608 Publicador Multicanal %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "canais":
		fmt.Printf("%-10s %-18s %8s %10s  %s\n", "ID", "CANAL", "LIMITE", "HASHTAGS", "THREAD")
		for _, c := range Canais() {
			thread := "não"
			if c.Thread {
				thread = "sim"
			}
			fmt.Printf("%-10s %-18s %8d %10d  %s\n", c.ID, c.Nome, c.Limite, c.MaxHashtags, thread)
		}
	case "adaptar", "validar", "plano":
		c, err := lerConteudo(args[1:])
		if err != nil {
			erro(err)
		}
		problemas := Validar(c, time.Now())
		if args[0] == "validar" {
			if len(problemas) == 0 {
				fmt.Println("folha válida: sem problemas")
			}
			for _, p := range problemas {
				fmt.Printf("[%s] %s: %s\n", p.Nivel, p.Campo, p.Mensagem)
			}
			if temErro(problemas) {
				os.Exit(1)
			}
			return
		}
		ads, err := AdaptarTodos(c, nil)
		if err != nil {
			erro(err)
		}
		if args[0] == "adaptar" {
			imprimirAdaptacoes(ads)
		} else {
			plano := MontarPlano(c, ads)
			fmt.Println(plano.Nota)
			for _, item := range plano.Itens {
				fmt.Printf("  %-18s %s · %d parte(s) · %s\n", item.Nome, item.Horario, item.Partes, item.Status)
			}
		}
	case "enviar":
		var urlDestino, canalID string
		var resto []string
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--url":
				i++
				if i < len(args) {
					urlDestino = args[i]
				}
			case "--canal":
				i++
				if i < len(args) {
					canalID = args[i]
				}
			default:
				resto = append(resto, args[i])
			}
		}
		if urlDestino == "" || canalID == "" {
			fmt.Fprintln(os.Stderr, "erro: enviar exige --url URL e --canal ID explícitos (nada é enviado sem você indicar o destino).")
			os.Exit(2)
		}
		c, err := lerConteudo(resto)
		if err != nil {
			erro(err)
		}
		ads, err := AdaptarTodos(c, []string{canalID})
		if err != nil {
			erro(err)
		}
		token := os.Getenv("ARA608_TOKEN")
		fmt.Printf("enviando %d parte(s) do canal %s para %s (token %s)…\n",
			len(ads[0].Partes), canalID, urlDestino, MascararSegredo(token))
		status, err := Enviar(urlDestino, token, ads[0], nil)
		if err != nil {
			erro(err)
		}
		fmt.Printf("destino respondeu HTTP %d\n", status)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			erro(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6080
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			erro(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "erro: comando desconhecido %q\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
