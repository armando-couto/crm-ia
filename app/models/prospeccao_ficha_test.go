package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCNAEPrefixoAceitaSecaoEDivisao(t *testing.T) {
	for _, p := range []string{"A", "G", "U", "45", "4711", "47112"} {
		if !CNAEPrefixoValido(p) {
			t.Errorf("prefixo %q deveria ser aceito", p)
		}
	}
	for _, p := range []string{"", "V", "Z", "g", "5", "5A", "GG", "562010", "4-5"} {
		if CNAEPrefixoValido(p) {
			t.Errorf("prefixo %q deveria ser recusado", p)
		}
	}
	// A seção chega em minúscula da tela e vira maiúscula na normalização.
	f := ProspFiltros{UFs: []string{"CE"}, CNAEPrefixos: []string{" g ", "45"}}
	f.Normalizar()
	if err := f.Validar(); err != nil || f.CNAEPrefixos[0] != "G" {
		t.Fatalf("seção do CNAE: %v %+v", err, f.CNAEPrefixos)
	}
	// Só a seção já basta como filtro obrigatório.
	if err := (ProspFiltros{CNAEPrefixos: []string{"G"}}).Validar(); err != nil {
		t.Fatalf("seção sozinha: %v", err)
	}
	f = ProspFiltros{CNAEPrefixos: []string{"V"}}
	if err := f.Validar(); err == nil || !strings.Contains(err.Error(), "A a U") {
		t.Fatalf("seção inexistente: %v", err)
	}
}

func TestFichaComCamposNovos(t *testing.T) {
	bruto := `{"cnpj":"11222333000181","socios":[{"nome":"ANA","faixa_etaria":"41 a 50 anos"},{"nome":"BIA","faixa_etaria":null}],
		"simples_opcao":"2018-01-01","simples_exclusao":null,"mei_opcao":null,"mei_exclusao":"2019-12-31",
		"regimes_historico":[{"ano":2023,"regime":"lucro_presumido"},{"ano":2024,"regime":"lucro_real"}],
		"dividas_historico":[{"referencia":"2026-T2","total":10.5,"inscricoes":1},{"referencia":"2026-T3","total":0,"inscricoes":0}],
		"filiais":[{"cnpj":"11222333000262","nome_fantasia":null,"abertura":"2020-02-02","municipio":"SOBRAL","uf":"CE","matriz":false,"situacao":"ativa","divida_total":120.75}],
		"filiais_total":7}`
	var e ProspEmpresa
	if err := json.Unmarshal([]byte(bruto), &e); err != nil {
		t.Fatal(err)
	}
	if e.Socios[0].FaixaEtaria == nil || *e.Socios[0].FaixaEtaria != "41 a 50 anos" || e.Socios[1].FaixaEtaria != nil {
		t.Fatalf("faixa etária: %+v", e.Socios)
	}
	if e.SimplesOpcao == nil || *e.SimplesOpcao != "2018-01-01" || e.SimplesExclusao != nil || e.MEIExclusao == nil {
		t.Fatalf("datas do Simples e do MEI: %+v", e)
	}
	if len(e.RegimesHistorico) != 2 || e.RegimesHistorico[1].Regime != RegimeLucroReal || len(e.DividasHistorico) != 2 ||
		e.DividasHistorico[0].Total != 10.5 || len(e.Filiais) != 1 || e.Filiais[0].DividaTotal == nil || e.FiliaisTotal != 7 {
		t.Fatalf("históricos e filiais: %+v", e)
	}
	// O retrato gravado no item volta com os campos novos (nomes do contrato).
	b, _ := json.Marshal(e)
	for _, campo := range []string{`"faixa_etaria":"41 a 50 anos"`, `"simples_opcao":"2018-01-01"`, `"mei_opcao":null`,
		`"regimes_historico":[{"ano":2023`, `"dividas_historico":[{"referencia":"2026-T2"`, `"filiais_total":7`,
		`"situacao":"ativa"`, `"nome_fantasia":null`} {
		if !strings.Contains(string(b), campo) {
			t.Errorf("faltou %s em %s", campo, b)
		}
	}

	// Ficha de uma base antiga: coleções saem vazias, não nulas.
	var velha ProspEmpresa
	_ = json.Unmarshal([]byte(`{"cnpj":"11222333000181"}`), &velha)
	velha.CompletarColecoes()
	b, _ = json.Marshal(velha)
	for _, campo := range []string{`"regimes_historico":[]`, `"dividas_historico":[]`, `"filiais":[]`, `"socios":[]`, `"telefones":[]`, `"cnaes_secundarios":[]`} {
		if !strings.Contains(string(b), campo) {
			t.Errorf("faltou %s em %s", campo, b)
		}
	}
}

func TestParciaisEEstatisticasNovas(t *testing.T) {
	var c ProspContagem
	_ = json.Unmarshal([]byte(`{"total":9,"total_modo":"exato","parciais":{"com_celular":1,"com_email":2,"com_divida":3,"com_fixo":4,"com_email_corporativo":5,"com_email_pessoal":null}}`), &c)
	if c.Parciais.ComFixo == nil || *c.Parciais.ComFixo != 4 || *c.Parciais.ComEmailCorporativo != 5 || c.Parciais.ComEmailPessoal != nil {
		t.Fatalf("parciais: %+v", c.Parciais)
	}
	b, _ := json.Marshal(ProspContagem{TotalModo: "teto"})
	if !strings.Contains(string(b), `"com_fixo":null,"com_email_corporativo":null,"com_email_pessoal":null`) {
		t.Fatalf("parciais nulas: %s", b)
	}

	var e ProspEstatisticas
	_ = json.Unmarshal([]byte(`{"empresas_ativas":28700000,"socios":25000000,"empresas_com_divida":1900000,"divida_total":1.5e12,
		"referencia_cnpj":"2026-11","referencia_pgfn":null,"referencia_regimes":"2025","atualizada_em":"2026-11-15T03:00:00Z",
		"variacao":{"empresas_ativas":0.4,"socios":null,"empresas_com_divida":-1.2}}`), &e)
	if e.EmpresasAtivas != 28700000 || e.ReferenciaPGFN != nil || *e.ReferenciaRegimes != "2025" ||
		*e.Variacao.EmpresasAtivas != 0.4 || e.Variacao.Socios != nil || *e.Variacao.EmpresasComDivida != -1.2 {
		t.Fatalf("estatísticas: %+v", e)
	}
}

func TestPesquisaRecenteValida(t *testing.T) {
	total := 120
	p := ProspPesquisaRecente{Filtros: ProspFiltros{UFs: []string{"ce"}}, Total: &total, TotalModo: "exato"}
	if err := p.Validar(); err != nil || p.Ordem != OrdemRelevancia || p.Filtros.UFs[0] != "CE" || p.Acao != PesquisaAcaoPrevia {
		t.Fatalf("pesquisa válida: %v %+v", err, p)
	}
	ruins := map[string]ProspPesquisaRecente{
		"sem filtro obrigatório": {Filtros: ProspFiltros{Portes: []string{"me"}}},
		"ordem inválida":         {Filtros: ProspFiltros{UFs: []string{"CE"}}, Ordem: "x"},
		"total negativo":         {Filtros: ProspFiltros{UFs: []string{"CE"}}, Total: func() *int { n := -1; return &n }()},
		"modo inválido":          {Filtros: ProspFiltros{UFs: []string{"CE"}}, TotalModo: "aproximado"},
		"ação inválida":          {Filtros: ProspFiltros{UFs: []string{"CE"}}, Acao: "exportar"},
	}
	for nome, r := range ruins {
		if err := r.Validar(); err == nil {
			t.Errorf("%s: esperava erro", nome)
		}
	}
	// A chave é a mesma para o mesmo filtro e muda com a ordem.
	a := ProspPesquisaRecente{Filtros: ProspFiltros{UFs: []string{"CE"}}, Ordem: OrdemRelevancia}
	b := a
	c := ProspPesquisaRecente{Filtros: ProspFiltros{UFs: []string{"CE"}}, Ordem: OrdemRecentes}
	ka, _, _ := a.chave()
	kb, _, _ := b.chave()
	kc, _, _ := c.chave()
	if ka != kb || ka == kc || len(ka) != 64 {
		t.Fatalf("chaves: %s %s %s", ka, kb, kc)
	}
}
