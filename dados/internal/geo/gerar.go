//go:build ignore

// Gera municipios.tsv a partir das fontes públicas (ver dados/README.md,
// seção "Municípios: código, coordenadas e população"):
//
//	go run ./internal/geo/gerar.go \
//	  -receita internal/amostra/catalogos/Municipios.zip \
//	  -tabmun /caminho/tabmun.csv \
//	  -coordenadas /caminho/municipios.csv \
//	  -populacao /caminho/populacao.json > internal/geo/municipios.tsv
//
// Chave: o código de município da Receita, que é o código TOM do SIAFI.
// O código do IBGE vem da tabela de municípios do SIAFI (Tesouro Nacional) e,
// na falta (município criado depois da última publicação da tabela), da
// coluna siafi_id da base de coordenadas.
package main

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var ufPorCodigo = map[string]string{
	"11": "RO", "12": "AC", "13": "AM", "14": "RR", "15": "PA", "16": "AP", "17": "TO",
	"21": "MA", "22": "PI", "23": "CE", "24": "RN", "25": "PB", "26": "PE", "27": "AL", "28": "SE", "29": "BA",
	"31": "MG", "32": "ES", "33": "RJ", "35": "SP", "41": "PR", "42": "SC", "43": "RS",
	"50": "MS", "51": "MT", "52": "GO", "53": "DF",
}

func falhar(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

func main() {
	receita := flag.String("receita", "", "Municipios.zip da Receita (CSV ;, ISO-8859-1)")
	tabmun := flag.String("tabmun", "", "tabmun.csv do Tesouro (SIAFI;CNPJ;NOME;UF;IBGE)")
	coordenadas := flag.String("coordenadas", "", "municipios.csv (codigo_ibge,nome,latitude,longitude,capital,codigo_uf,siafi_id,...)")
	populacao := flag.String("populacao", "", "JSON da API de agregados do IBGE (tabela 6579, variável 9324)")
	flag.Parse()
	if *receita == "" || *tabmun == "" || *coordenadas == "" || *populacao == "" {
		falhar("informe -receita, -tabmun, -coordenadas e -populacao")
	}

	// 1. municípios da Receita (a chave)
	z, err := zip.OpenReader(*receita)
	if err != nil || len(z.File) != 1 {
		falhar("zip da Receita: %v", err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		falhar("%v", err)
	}
	leitor := csv.NewReader(charmap.ISO8859_1.NewDecoder().Reader(r))
	leitor.Comma = ';'
	nomes := map[string]string{}
	for {
		reg, err := leitor.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			falhar("Receita: %v", err)
		}
		nomes[strings.TrimSpace(reg[0])] = strings.TrimSpace(reg[1])
	}

	// 2. SIAFI → IBGE (Tesouro)
	ibge := map[string]string{}
	dados, err := os.ReadFile(*tabmun)
	if err != nil {
		falhar("%v", err)
	}
	for _, l := range strings.Split(string(dados), "\n") {
		p := strings.Split(strings.TrimRight(l, "\r"), ";")
		if len(p) == 5 {
			ibge[strings.TrimSpace(p[0])] = strings.TrimSpace(p[4])
		}
	}

	// 3. coordenadas da sede (e siafi_id como reserva)
	type coord struct{ lat, lon, siafi string }
	coords := map[string]coord{}
	ibgeDoSiafi := map[string]string{}
	arq, err := os.Open(*coordenadas)
	if err != nil {
		falhar("%v", err)
	}
	cr := csv.NewReader(arq)
	cab, err := cr.Read()
	if err != nil {
		falhar("%v", err)
	}
	col := map[string]int{}
	for i, c := range cab {
		col[strings.TrimSpace(c)] = i
	}
	for {
		reg, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			falhar("coordenadas: %v", err)
		}
		c := coord{lat: reg[col["latitude"]], lon: reg[col["longitude"]], siafi: fmt.Sprintf("%04s", reg[col["siafi_id"]])}
		coords[reg[col["codigo_ibge"]]] = c
		ibgeDoSiafi[c.siafi] = reg[col["codigo_ibge"]]
	}

	// 4. população estimada (IBGE)
	var agregado []struct {
		Resultados []struct {
			Series []struct {
				Localidade struct {
					ID string `json:"id"`
				} `json:"localidade"`
				Serie map[string]string `json:"serie"`
			} `json:"series"`
		} `json:"resultados"`
	}
	dados, err = os.ReadFile(*populacao)
	if err != nil {
		falhar("%v", err)
	}
	if err := json.Unmarshal(dados, &agregado); err != nil || len(agregado) == 0 || len(agregado[0].Resultados) == 0 {
		falhar("população: %v", err)
	}
	habitantes := map[string]string{}
	ano := ""
	for _, s := range agregado[0].Resultados[0].Series {
		for a, v := range s.Serie {
			if _, err := strconv.Atoi(v); err == nil {
				habitantes[s.Localidade.ID] = v
				ano = a
			}
		}
	}

	codigos := make([]string, 0, len(nomes))
	for c := range nomes {
		codigos = append(codigos, c)
	}
	sort.Strings(codigos)
	fmt.Printf("# Municípios: código da Receita (TOM/SIAFI), código do IBGE, UF, nome da Receita, latitude e longitude da sede, população estimada pelo IBGE (%s).\n", ano)
	fmt.Println("# Gerado por internal/geo/gerar.go; fontes em dados/README.md. Campo vazio = sem correspondência.")
	sem := 0
	for _, c := range codigos {
		i := ibge[c]
		if i == "" {
			i = ibgeDoSiafi[c]
		}
		uf, lat, lon, hab := "", "", "", ""
		if i != "" {
			uf = ufPorCodigo[i[:2]]
			lat, lon, hab = coords[i].lat, coords[i].lon, habitantes[i]
		}
		if lat == "" || hab == "" {
			sem++
			fmt.Fprintf(os.Stderr, "sem correspondência completa: %s %s (IBGE %q)\n", c, nomes[c], i)
		}
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c, i, uf, nomes[c], lat, lon, hab)
	}
	fmt.Fprintf(os.Stderr, "%d municípios, %d sem correspondência completa\n", len(codigos), sem)
}
