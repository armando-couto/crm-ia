package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
)

func TestMunicipioProximoPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	status, r := chamar(t, srv, "GET", "/v1/municipios/proximo?lat=-3.7275&lon=-38.5275", tokenTeste, nil)
	if status != 200 || r["codigo"].(float64) != 1389 || r["nome"] != "FORTALEZA" || r["uf"] != "CE" || r["distancia_km"].(float64) > 5 {
		t.Fatalf("próximo: %d %v", status, r)
	}
	if len(r) != 4 {
		t.Fatalf("chaves do contrato: %v", r)
	}
	for _, q := range []string{"", "?lat=-3.7", "?lat=abc&lon=-38", "?lat=91&lon=0", "?lat=0&lon=-181", "?lat=NaN&lon=0"} {
		if status, r := chamar(t, srv, "GET", "/v1/municipios/proximo"+q, tokenTeste, nil); status != 422 || r["erro"] == "" {
			t.Errorf("%q: %d %v", q, status, r)
		}
	}
	if status, _ := chamar(t, srv, "GET", "/v1/municipios/proximo?lat=-3.7&lon=-38.5", "", nil); status != 401 {
		t.Fatalf("sem token: %d", status)
	}
	// não depende da base carregada
	semBase := montar(t, carga.EsquemaServico, &cargasFalsas{})
	if status, r := chamar(t, semBase, "GET", "/v1/municipios/proximo?lat=-23.56&lon=-46.65", tokenTeste, nil); status != 200 || r["codigo"].(float64) != 7107 {
		t.Fatalf("sem base: %d %v", status, r)
	}
}

func TestFiltrosNovosPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	// filtros e ordem novos no formato do contrato
	pedido := map[string]any{"filtros": map[string]any{"raio_km": 50, "raio_municipio": 1389, "regimes": []string{"simples", "lucro_presumido"},
		"habitantes_min": 10000, "com_fixo": true, "email_tipo": "corporativo"}, "ordem": "capital_asc"}
	status, r := chamar(t, srv, "POST", "/v1/empresas/contagem", tokenTeste, pedido)
	if status != 200 || r["total"].(float64) == 0 {
		t.Fatalf("contagem: %d %v", status, r)
	}
	status, r = chamar(t, srv, "POST", "/v1/empresas/previa", tokenTeste, pedido)
	if status != 200 || r["ordem_aplicada"] != "capital_asc" || len(r["itens"].([]any)) == 0 {
		t.Fatalf("prévia: %d %v", status, r)
	}
	for _, i := range r["itens"].([]any) {
		if reg := i.(map[string]any)["regime"]; reg != "simples" && reg != "lucro_presumido" {
			t.Fatalf("regime na prévia: %v", i)
		}
	}
	for _, ordem := range []string{"razao", "municipio"} {
		status, r := chamar(t, srv, "POST", "/v1/empresas/candidatos", tokenTeste, map[string]any{"filtros": map[string]any{"municipios": []int{1389}, "logradouro": "acacias", "socio_nome": "exemplo"}, "ordem": ordem})
		if status != 200 || r["ordem_aplicada"] != ordem || len(r["cnpjs"].([]any)) == 0 {
			t.Fatalf("candidatos em %s: %d %v", ordem, status, r)
		}
	}
	casos := []struct {
		filtros map[string]any
		trecho  string
	}{
		{map[string]any{"ufs": []string{"CE"}, "regimes": []string{"mei"}}, "regime inválido"},
		{map[string]any{"raio_km": 10}, "raio_km e raio_municipio vão juntos"},
		{map[string]any{"raio_km": 500, "raio_municipio": 1389}, "raio_km deve ficar entre"},
		{map[string]any{"ufs": []string{"CE"}, "habitantes_min": 10, "habitantes_max": 1}, "habitantes_min passa de habitantes_max"},
		{map[string]any{"ufs": []string{"CE"}, "capital_min": 10, "capital_max": 1}, "o mínimo passa do máximo"},
		{map[string]any{"ufs": []string{"CE"}, "email_tipo": "x"}, "email_tipo"},
		{map[string]any{"municipios": []int{1389}, "numero": "10"}, "numero só vale junto com logradouro"},
		{map[string]any{"ufs": []string{"CE"}, "socio_nome": "maria"}, "exigem municipios"},
	}
	for _, c := range casos {
		status, r := chamar(t, srv, "POST", "/v1/empresas/contagem", tokenTeste, map[string]any{"filtros": c.filtros})
		if status != 422 || !strings.Contains(fmt.Sprint(r["erro"]), c.trecho) {
			t.Errorf("%v: %d %v, esperado 422 com %q", c.filtros, status, r, c.trecho)
		}
	}
	if status, r := chamar(t, srv, "POST", "/v1/empresas/candidatos", tokenTeste, map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}}, "ordem": "alfabetica"}); status != 422 {
		t.Fatalf("ordem inválida: %d %v", status, r)
	}
}

func TestCatalogoDeMunicipiosComCamposNovosPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	_, r := chamar(t, srv, "GET", "/v1/catalogos/municipios?codigos=1389", tokenTeste, nil)
	m := r["itens"].([]any)[0].(map[string]any)
	if m["habitantes"].(float64) < 2_000_000 || m["lat"].(float64) > -3 || m["lon"].(float64) > -38 {
		t.Fatalf("município com população e coordenadas: %v", m)
	}
	for _, chave := range []string{"codigo", "nome", "uf", "empresas", "habitantes", "lat", "lon"} {
		if _, ok := m[chave]; !ok {
			t.Fatalf("falta %s: %v", chave, m)
		}
	}
}

func TestCargaDosRegimesPelaAPI(t *testing.T) {
	cargas := &cargasFalsas{situacao: carga.EstadoCarga{Estado: "ociosa", Arquivos: []carga.EstadoArquivo{}}}
	srv := montar(t, carga.EsquemaAmostra, cargas)
	if status, r := chamar(t, srv, "POST", "/v1/cargas", tokenTeste, map[string]string{"fonte": "regimes"}); status != 202 || r["ok"] != true {
		t.Fatalf("carga dos regimes: %d %v", status, r)
	}
	if len(cargas.pedidas) != 1 || cargas.pedidas[0] != "regimes" {
		t.Fatalf("cargas pedidas: %v", cargas.pedidas)
	}
	if status, r := chamar(t, srv, "POST", "/v1/cargas", tokenTeste, map[string]string{"fonte": "simples"}); status != 422 || !strings.Contains(fmt.Sprint(r["erro"]), "regimes") {
		t.Fatalf("fonte inválida: %d %v", status, r)
	}
}
