package geo

import (
	"archive/zip"
	"encoding/csv"
	"io"
	"math"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestTSVCobreOCatalogoDaReceita(t *testing.T) {
	// o catálogo de municípios embutido na amostra é o oficial da Receita
	z, err := zip.OpenReader("../amostra/catalogos/Municipios.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	leitor := csv.NewReader(charmap.ISO8859_1.NewDecoder().Reader(r))
	leitor.Comma = ';'
	semCoord := []string{}
	total := 0
	for {
		reg, err := leitor.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		total++
		var cod int
		for _, c := range reg[0] {
			cod = cod*10 + int(c-'0')
		}
		m, ok := Buscar(cod)
		if !ok {
			t.Fatalf("município da Receita fora da referência: %v", reg)
		}
		if m.Nome != strings.TrimSpace(reg[1]) {
			t.Fatalf("nome diferente da Receita: %q x %q", m.Nome, reg[1])
		}
		if !m.TemCoord || !m.TemPop || m.IBGE == 0 {
			semCoord = append(semCoord, reg[0]+" "+reg[1])
		}
	}
	if total < 5500 || Quantos() != total {
		t.Fatalf("%d municípios na Receita, %d na referência", total, Quantos())
	}
	// só o "município" EXTERIOR não tem correspondência
	if strings.Join(semCoord, ",") != "9707 EXTERIOR" {
		t.Fatalf("sem correspondência: %v", semCoord)
	}
}

func TestReferenciasConhecidas(t *testing.T) {
	casos := []struct {
		codigo, ibge int
		uf, nome     string
		lat, lon     float64
		popMin       int
	}{
		{1389, 2304400, "CE", "FORTALEZA", -3.72, -38.54, 2_000_000},
		{7107, 3550308, "SP", "SAO PAULO", -23.53, -46.64, 11_000_000},
		{9701, 5300108, "DF", "BRASILIA", -15.78, -47.93, 2_500_000},
		{1182, 5101837, "MT", "BOA ESPERANCA DO NORTE", -13.51, -55.15, 1_000}, // criado depois da tabela do SIAFI
	}
	for _, c := range casos {
		m, ok := Buscar(c.codigo)
		if !ok || m.IBGE != c.ibge || m.UF != c.uf || m.Nome != c.nome || math.Abs(m.Lat-c.lat) > 0.05 || math.Abs(m.Lon-c.lon) > 0.05 || m.Habitantes < c.popMin {
			t.Errorf("%d: %+v", c.codigo, m)
		}
	}
	if m, ok := Buscar(9707); !ok || m.TemCoord || m.TemPop {
		t.Errorf("EXTERIOR sem coordenadas nem população: %+v", m)
	}
	if _, ok := Buscar(9999); ok {
		t.Error("código inexistente")
	}
}

func TestLerToleraLinhasRuins(t *testing.T) {
	lista, indice := Ler("# comentário\n0001\t1\tRO\tA\t-1.5\t-60\t10\r\n0002\t\tRO\tB\t\t\t\nlixo\n0003\t3\tRO\tC\t95\t0\tx\n0001\t9\tRO\tdup\t0\t0\t1\n")
	if len(lista) != 3 || len(indice) != 3 {
		t.Fatalf("%+v", lista)
	}
	if a := lista[0]; !a.TemCoord || !a.TemPop || a.Habitantes != 10 || a.IBGE != 1 {
		t.Fatalf("%+v", a)
	}
	if b := lista[1]; b.TemCoord || b.TemPop || b.IBGE != 0 {
		t.Fatalf("%+v", b)
	}
	if c := lista[2]; c.TemCoord || c.TemPop {
		t.Fatalf("latitude fora do intervalo e população inválida: %+v", c)
	}
}

func TestDistanciaEHaversine(t *testing.T) {
	// Fortaleza x São Paulo: cerca de 2.370 km entre as sedes
	f, _ := Buscar(1389)
	s, _ := Buscar(7107)
	if d := Distancia(f.Lat, f.Lon, s.Lat, s.Lon); d < 2300 || d > 2450 {
		t.Fatalf("Fortaleza x São Paulo = %.0f km", d)
	}
	if d := Distancia(-3, -38, -3, -38); d != 0 {
		t.Fatalf("mesmo ponto = %f", d)
	}
	// um grau de latitude ≈ 111,2 km
	if d := Distancia(0, 0, 1, 0); math.Abs(d-111.2) > 0.2 {
		t.Fatalf("um grau = %f", d)
	}
}

func TestNoRaio(t *testing.T) {
	c, _ := Buscar(1389)
	dentro, ok := NoRaio(1389, 30)
	if !ok || len(dentro) < 3 {
		t.Fatalf("Fortaleza, 30 km: %v", dentro)
	}
	tem := map[int]bool{}
	for _, cod := range dentro {
		tem[cod] = true
		m, _ := Buscar(cod)
		if Distancia(c.Lat, c.Lon, m.Lat, m.Lon) > 30 {
			t.Fatalf("%d fora do raio", cod)
		}
	}
	if !tem[1389] || !tem[1373] /* Caucaia */ || tem[7107] {
		t.Fatalf("raio de Fortaleza: %v", dentro)
	}
	maior, _ := NoRaio(1389, 300)
	if len(maior) <= len(dentro) {
		t.Fatal("raio maior deveria ter mais municípios")
	}
	if _, ok := NoRaio(9707, 10); ok {
		t.Fatal("centro sem coordenadas")
	}
	if _, ok := NoRaio(9999, 10); ok {
		t.Fatal("centro inexistente")
	}
}

func TestComHabitantes(t *testing.T) {
	min, max := 2_000_000, 3_000_000
	faixa := ComHabitantes(&min, &max)
	tem := map[int]bool{}
	for _, c := range faixa {
		tem[c] = true
		m, _ := Buscar(c)
		if m.Habitantes < min || m.Habitantes > max {
			t.Fatalf("%+v fora da faixa", m)
		}
	}
	if !tem[1389] || tem[7107] {
		t.Fatalf("faixa de 2 a 3 milhões: %v", faixa)
	}
	grandes := ComHabitantes(&max, nil)
	if len(grandes) < 2 || len(grandes) > 6 {
		t.Fatalf("acima de 3 milhões: %v", grandes)
	}
	if todosComPop := ComHabitantes(nil, nil); len(todosComPop) != Quantos()-1 {
		t.Fatalf("sem limite: %d de %d", len(todosComPop), Quantos())
	}
}

func TestProximo(t *testing.T) {
	// Praça do Ferreira, centro de Fortaleza
	m, d, ok := Proximo(-3.7275, -38.5275)
	if !ok || m.Codigo != 1389 || d > 5 {
		t.Fatalf("centro de Fortaleza: %+v a %.1f km", m, d)
	}
	// Avenida Paulista
	if m, _, _ := Proximo(-23.5614, -46.6559); m.Codigo != 7107 {
		t.Fatalf("Paulista: %+v", m)
	}
	// longe de tudo continua devolvendo o mais perto, com a distância
	if m, d, ok := Proximo(0, 0); !ok || d < 2000 || m.Codigo == 0 {
		t.Fatalf("oceano: %+v %.0f", m, d)
	}
}
