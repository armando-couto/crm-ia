package api

import (
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
)

func TestEstatisticasPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	if status, r := chamar(t, srv, "GET", "/v1/estatisticas", "", nil); status != 401 {
		t.Fatalf("sem token: %d %v", status, r)
	}
	status, r := chamar(t, srv, "GET", "/v1/estatisticas", tokenTeste, nil)
	if status != 200 || len(r) != 9 {
		t.Fatalf("estatísticas: %d %v", status, r)
	}
	for _, chave := range []string{"empresas_ativas", "socios", "empresas_com_divida", "divida_total"} {
		if v, ok := r[chave].(float64); !ok || v <= 0 {
			t.Errorf("%s = %v", chave, r[chave])
		}
	}
	if r["referencia_cnpj"] != "2026-11" || r["referencia_pgfn"] != "2026-T3" || r["referencia_regimes"] != "amostra" || r["atualizada_em"] == nil {
		t.Errorf("referências: %v", r)
	}
	v, ok := r["variacao"].(map[string]any)
	if !ok || len(v) != 3 || v["empresas_ativas"] == nil || v["socios"] == nil || v["empresas_com_divida"] == nil {
		t.Errorf("variação: %v", r["variacao"])
	}

	// base ainda não carregada: 503, como as demais consultas
	vazio := montar(t, carga.EsquemaServico, &cargasFalsas{})
	if status, r := chamar(t, vazio, "GET", "/v1/estatisticas", tokenTeste, nil); status != 503 {
		t.Fatalf("estatísticas sem base: %d %v", status, r)
	}
}

func TestContagemComParciaisNovasPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	status, r := chamar(t, srv, "POST", "/v1/empresas/contagem", tokenTeste, map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}, "cnae_prefixos": []string{"G"}}})
	p, ok := r["parciais"].(map[string]any)
	if status != 200 || !ok || len(p) != 6 {
		t.Fatalf("contagem: %d %v", status, r)
	}
	for _, chave := range []string{"com_celular", "com_email", "com_divida", "com_fixo", "com_email_corporativo", "com_email_pessoal"} {
		if _, ok := p[chave].(float64); !ok {
			t.Errorf("parcial %s = %v", chave, p[chave])
		}
	}
	if status, r := chamar(t, srv, "POST", "/v1/empresas/contagem", tokenTeste, map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}, "cnae_prefixos": []string{"V"}}}); status != 422 {
		t.Fatalf("seção inexistente: %d %v", status, r)
	}
}

func TestCatalogoDeSecoesPelaAPI(t *testing.T) {
	srv := montar(t, carga.EsquemaAmostra, &cargasFalsas{})
	status, r := chamar(t, srv, "GET", "/v1/catalogos/cnaes?q=G", tokenTeste, nil)
	itens, _ := r["itens"].([]any)
	if status != 200 || len(itens) != 4 {
		t.Fatalf("seção G: %d %v", status, r)
	}
	if s := itens[0].(map[string]any); s["codigo"] != "G" || s["nivel"] != "secao" || s["prefixo"] != "G" {
		t.Fatalf("item de seção: %v", s)
	}
	if d := itens[1].(map[string]any); d["codigo"] != "45" || d["nivel"] != "divisao" || d["prefixo"] != "45" {
		t.Fatalf("item de divisão: %v", d)
	}
	if status, r := chamar(t, srv, "GET", "/v1/catalogos/cnaes?nivel=secao&limite=50", tokenTeste, nil); status != 200 || len(r["itens"].([]any)) != 21 {
		t.Fatalf("nível seção: %d %v", status, r)
	}
}
