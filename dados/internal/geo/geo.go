// Package geo guarda a referência dos municípios: o código da Receita (TOM do
// SIAFI) ligado ao código do IBGE, às coordenadas da sede e à população
// estimada. Serve os filtros por raio e por número de habitantes, os campos
// do catálogo de municípios e a busca do município mais próximo.
//
// A tabela é embutida (municipios.tsv) e gerada por gerar.go a partir de
// fontes públicas; ver dados/README.md. Código sem correspondência (por
// exemplo 9707, EXTERIOR) fica sem coordenadas e sem população: não entra nos
// filtros de raio e de habitantes e sai com null no catálogo.
package geo

import (
	_ "embed"
	"math"
	"sort"
	"strconv"
	"strings"
)

//go:embed municipios.tsv
var municipiosTSV string

// Municipio é uma linha da referência.
type Municipio struct {
	Codigo     int // código da Receita (TOM)
	IBGE       int // 0 = sem correspondência
	UF         string
	Nome       string // nome como a Receita publica
	Lat, Lon   float64
	TemCoord   bool
	Habitantes int
	TemPop     bool
}

// raioTerra em km (esfera média, suficiente para distâncias entre sedes).
const raioTerra = 6371.0088

var (
	todos     []Municipio
	porCodigo map[int]int
)

func init() {
	todos, porCodigo = Ler(municipiosTSV)
}

// Ler interpreta o TSV (código, IBGE, UF, nome, latitude, longitude,
// habitantes). Linhas começadas por # são comentário; campo vazio = sem dado.
func Ler(tsv string) ([]Municipio, map[int]int) {
	var lista []Municipio
	indice := map[int]int{}
	for _, l := range strings.Split(tsv, "\n") {
		l = strings.TrimRight(l, "\r")
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) != 7 {
			continue
		}
		cod, err := strconv.Atoi(c[0])
		if err != nil || cod <= 0 {
			continue
		}
		m := Municipio{Codigo: cod, UF: c[2], Nome: c[3]}
		m.IBGE, _ = strconv.Atoi(c[1])
		lat, e1 := strconv.ParseFloat(c[4], 64)
		lon, e2 := strconv.ParseFloat(c[5], 64)
		if e1 == nil && e2 == nil && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180 {
			m.Lat, m.Lon, m.TemCoord = lat, lon, true
		}
		if h, err := strconv.Atoi(c[6]); err == nil && h >= 0 {
			m.Habitantes, m.TemPop = h, true
		}
		if _, repetido := indice[cod]; repetido {
			continue
		}
		indice[cod] = len(lista)
		lista = append(lista, m)
	}
	return lista, indice
}

// Buscar devolve a referência de um município pelo código da Receita.
func Buscar(codigo int) (Municipio, bool) {
	i, ok := porCodigo[codigo]
	if !ok {
		return Municipio{}, false
	}
	return todos[i], true
}

// Quantos é o número de municípios na referência.
func Quantos() int { return len(todos) }

// Distancia em km entre dois pontos (haversine).
func Distancia(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * raioTerra * math.Asin(math.Min(1, math.Sqrt(a)))
}

// NoRaio devolve os códigos dos municípios cuja sede fica a até km da sede do
// centro (o próprio centro incluído), em ordem crescente. ok=false quando o
// centro não tem coordenadas.
func NoRaio(centro int, km float64) ([]int, bool) {
	c, existe := Buscar(centro)
	if !existe || !c.TemCoord {
		return nil, false
	}
	var codigos []int
	for _, m := range todos {
		if m.TemCoord && Distancia(c.Lat, c.Lon, m.Lat, m.Lon) <= km {
			codigos = append(codigos, m.Codigo)
		}
	}
	sort.Ints(codigos)
	return codigos, true
}

// ComHabitantes devolve os códigos dos municípios com população entre min e
// max (inclusive; nil = sem limite), em ordem crescente. Município sem
// população conhecida fica de fora.
func ComHabitantes(min, max *int) []int {
	var codigos []int
	for _, m := range todos {
		if !m.TemPop || (min != nil && m.Habitantes < *min) || (max != nil && m.Habitantes > *max) {
			continue
		}
		codigos = append(codigos, m.Codigo)
	}
	sort.Ints(codigos)
	return codigos
}

// Proximo devolve o município cuja sede fica mais perto do ponto e a
// distância em km. ok=false só se a referência não tiver coordenadas.
func Proximo(lat, lon float64) (Municipio, float64, bool) {
	melhor, dist := -1, math.Inf(1)
	for i, m := range todos {
		if !m.TemCoord {
			continue
		}
		if d := Distancia(lat, lon, m.Lat, m.Lon); d < dist || (d == dist && m.Codigo < todos[melhor].Codigo) {
			melhor, dist = i, d
		}
	}
	if melhor < 0 {
		return Municipio{}, 0, false
	}
	return todos[melhor], dist, true
}
