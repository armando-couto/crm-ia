package busca

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
)

// Parciais novas (fixo, e-mail corporativo e pessoal) nas três formas de
// contagem: cubo, tabela de busca exata e CNAE em qualquer posição.
func TestParciaisNovasConferemComOSQLDireto(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	casos := []struct {
		nome string
		f    Filtros
		onde string
	}{
		{"cubo por UF", Filtros{UFs: []string{"CE", "SP"}}, `b.uf IN ('CE', 'SP') AND NOT b.pf`},
		{"cubo UF e CNAE", Filtros{UFs: []string{"CE"}, CnaePrefixos: []string{"47"}}, `b.uf = 'CE' AND b.cnae::text LIKE '47%' AND NOT b.pf`},
		{"tabela de busca", Filtros{UFs: []string{"SP"}, AberturaDe: "2005-01-01"}, `b.uf = 'SP' AND b.data_inicio >= '2005-01-01' AND NOT b.pf`},
		{"qualquer posição", Filtros{Cnaes: []int{5611203}, CnaeSecundario: true, IncluirPF: true}, `5611203 = ANY(b.cnaes)`},
		{"e-mail pessoal como sinal", Filtros{UFs: []string{"CE"}, EmailTipo: EmailPessoal}, `b.uf = 'CE' AND b.email_pessoal AND NOT b.pf`},
		{"e-mail corporativo como sinal", Filtros{Municipios: []int{1389}, EmailTipo: EmailCorporativo}, `b.municipio = 1389 AND b.tem_email AND NOT b.email_pessoal AND NOT b.pf`},
	}
	for _, c := range casos {
		r, err := s.Contar(ctx, c.f)
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		if r.TotalModo != "exato" || r.Total != contarSQL(t, c.onde) || r.Total == 0 {
			t.Fatalf("%s: total %+v, SQL %d", c.nome, r, contarSQL(t, c.onde))
		}
		p := r.Parciais
		for _, v := range []struct {
			campo  string
			valor  *int64
			recort string
		}{{"com_celular", p.ComCelular, "b.tem_celular"}, {"com_fixo", p.ComFixo, "b.tem_fixo"},
			{"com_email_corporativo", p.ComEmailCorporativo, "b.tem_email AND NOT b.email_pessoal"}, {"com_email_pessoal", p.ComEmailPessoal, "b.email_pessoal"}} {
			esperado := contarSQL(t, c.onde+" AND "+v.recort)
			if v.valor == nil || *v.valor != esperado {
				t.Errorf("%s, %s = %v, SQL %d", c.nome, v.campo, v.valor, esperado)
			}
		}
	}
}

func TestCatalogoDeCnaesComSecoesEPrefixos(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	for _, q := range []string{"G", "g", "seção G", "secao g"} {
		r, err := s.CatalogoCnaes(ctx, q, "", "", 0)
		if err != nil || len(r) != 4 || r[0] != (ItemCnae{Codigo: "G", Descricao: "Comércio; reparação de veículos automotores e motocicletas", Nivel: "secao", Prefixo: "G"}) {
			t.Fatalf("%q: %+v %v", q, r, err)
		}
		for i, d := range []string{"45", "46", "47"} {
			if r[i+1].Nivel != "divisao" || r[i+1].Codigo != d || r[i+1].Prefixo != d {
				t.Fatalf("%q: divisões da seção G = %+v", q, r)
			}
		}
	}
	if r, _ := s.CatalogoCnaes(ctx, "comercio", "", "", 0); len(r) == 0 || r[0].Codigo != "G" || r[0].Nivel != "secao" {
		t.Fatalf("seção primeiro na busca por texto: %+v", r)
	}
	if r, _ := s.CatalogoCnaes(ctx, "", "secao", "", 50); len(r) != 21 || r[0].Codigo != "A" || r[20].Codigo != "U" {
		t.Fatalf("seções: %+v", r)
	}
	if r, _ := s.CatalogoCnaes(ctx, "4711302", "", "", 0); len(r) != 1 || r[0].Prefixo != "4711302" || r[0].Nivel != "subclasse" {
		t.Fatalf("prefixo da subclasse: %+v", r)
	}
	if r, _ := s.CatalogoCnaes(ctx, "", "", "G,45, i", 0); len(r) != 3 {
		t.Fatalf("códigos com letra de seção: %+v", r)
	}

	// cnae_prefixos com a letra da seção: as subclasses das divisões dela
	porLetra, err := s.Contar(ctx, Filtros{UFs: []string{"CE", "SP"}, CnaePrefixos: []string{"g"}})
	if err != nil {
		t.Fatal(err)
	}
	porDivisao, err := s.Contar(ctx, Filtros{UFs: []string{"CE", "SP"}, CnaePrefixos: []string{"45", "46", "47"}})
	if err != nil || porLetra.Total != porDivisao.Total || porLetra.Total != contarSQL(t, `b.uf IN ('CE', 'SP') AND b.cnae / 100000 BETWEEN 45 AND 47 AND NOT b.pf`) || porLetra.Total == 0 {
		t.Fatalf("seção G = %+v, divisões 45 a 47 = %+v %v", porLetra, porDivisao, err)
	}
	if r, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}, CnaePrefixos: []string{"Q", "M"}}); err != nil ||
		r.Total != contarSQL(t, `b.uf = 'CE' AND (b.cnae / 100000 BETWEEN 86 AND 88 OR b.cnae / 100000 BETWEEN 69 AND 75) AND NOT b.pf`) {
		t.Fatalf("seções Q e M = %+v %v", r, err)
	}
	for _, v := range []string{"V", "Z", "GG", "4"} {
		var ef *ErroFiltro
		if _, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}, CnaePrefixos: []string{v}}); !errors.As(err, &ef) || !strings.Contains(ef.Mensagem, "letra da seção") {
			t.Errorf("prefixo %q: %v", v, err)
		}
	}
}

func TestFichaComHistoricosEFiliais(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	// uma empresa com dívida hoje, regimes em mais de um ano e sócios
	var cnpj, raiz string
	if err := poolTeste.QueryRow(ctx, `SELECT f.cnpj, f.cnpj_basico FROM prospec_amostra.base_ativa f JOIN prospec_amostra.divida d USING (cnpj)
WHERE NOT f.pf AND (SELECT count(*) FROM prospec_amostra.regime_ano r WHERE r.cnpj_basico = f.cnpj_basico) >= 2
  AND EXISTS (SELECT 1 FROM prospec_amostra.socio so WHERE so.cnpj_basico = f.cnpj_basico)
ORDER BY f.id LIMIT 1`).Scan(&cnpj, &raiz); err != nil {
		t.Fatal(err)
	}
	e, err := s.Empresa(ctx, cnpj, false)
	if err != nil {
		t.Fatal(err)
	}
	// regimes: todos os anos, do mais antigo ao mais novo
	esperado := consultarTexto(t, `SELECT string_agg(ano || ':' || regime, ' ' ORDER BY ano) FROM prospec_amostra.regime_ano WHERE cnpj_basico = $1`, raiz)
	var anos []string
	for i, r := range e.RegimesHistorico {
		cod := 0
		for c, n := range carga.NomesRegime {
			if n == r.Regime {
				cod = int(c)
			}
		}
		anos = append(anos, fmt.Sprintf("%d:%d", r.Ano, cod))
		if i > 0 && r.Ano <= e.RegimesHistorico[i-1].Ano {
			t.Fatalf("regimes fora de ordem: %+v", e.RegimesHistorico)
		}
	}
	if strings.Join(anos, " ") != esperado {
		t.Fatalf("regimes_historico = %v, esperado %s", anos, esperado)
	}
	// dívida: um item por trimestre guardado, o último igual à dívida em uso
	if len(e.DividasHistorico) != 4 || e.DividasHistorico[0].Referencia != "2025-T4" || e.DividasHistorico[3].Referencia != "2026-T3" {
		t.Fatalf("dividas_historico = %+v", e.DividasHistorico)
	}
	if e.Divida == nil || e.DividasHistorico[3].Total != e.Divida.Total || e.DividasHistorico[3].Inscricoes != e.Divida.Inscricoes {
		t.Fatalf("último trimestre %+v diferente da dívida em uso %+v", e.DividasHistorico[3], e.Divida)
	}
	// filiais: todos os estabelecimentos ativos da raiz (até 50), na ordem do CNPJ, com o próprio
	total := int(contarSQL(t, `f.cnpj_basico = $1`, raiz))
	if e.FiliaisTotal != total || len(e.Filiais) != min(total, MaximoFiliais) {
		t.Fatalf("filiais: %d de %d, SQL %d", len(e.Filiais), e.FiliaisTotal, total)
	}
	proprio, matrizes := false, 0
	for i, f := range e.Filiais {
		if !strings.HasPrefix(f.CNPJ, raiz) || f.Situacao != "ativa" || f.Municipio == "" || f.UF == "" || (i > 0 && f.CNPJ <= e.Filiais[i-1].CNPJ) {
			t.Fatalf("filial fora do contrato: %+v", f)
		}
		if f.CNPJ == cnpj {
			proprio = true
			if f.DividaTotal == nil || *f.DividaTotal != e.Divida.Total {
				t.Fatalf("dívida da própria filial = %v", f.DividaTotal)
			}
		}
		if f.Matriz {
			matrizes++
		}
	}
	if !proprio || matrizes != 1 || !e.Filiais[0].Matriz {
		t.Fatalf("filiais sem o próprio estabelecimento ou sem a matriz primeiro: %+v", e.Filiais)
	}
	// sócios com faixa etária
	if len(e.Socios) == 0 {
		t.Fatal("sem sócios")
	}
	for _, so := range e.Socios {
		if so.FaixaEtaria == nil || !strings.HasSuffix(*so.FaixaEtaria, " anos") {
			t.Fatalf("sócio sem faixa etária: %+v", so)
		}
	}

	// datas do Simples e do MEI, iguais às da base
	var cnpjMEI string
	if err := poolTeste.QueryRow(ctx, `SELECT cnpj FROM prospec_amostra.base_ativa WHERE mei AND mei_opcao IS NOT NULL ORDER BY id LIMIT 1`).Scan(&cnpjMEI); err != nil {
		t.Fatal(err)
	}
	m, err := s.Empresa(ctx, cnpjMEI, true)
	if err != nil || !m.MEI || m.MeiOpcao == nil || m.SimplesOpcao == nil || m.MeiExclusao != nil {
		t.Fatalf("MEI: %+v %v", m, err)
	}
	if consultarTexto(t, `SELECT to_char(mei_opcao, 'YYYY-MM-DD') || '|' || to_char(simples_opcao, 'YYYY-MM-DD') FROM prospec_amostra.base_ativa WHERE cnpj = $1`, cnpjMEI) != *m.MeiOpcao+"|"+*m.SimplesOpcao {
		t.Fatalf("datas do MEI = %v %v", *m.MeiOpcao, *m.SimplesOpcao)
	}
	if n := contarSQL(t, `f.mei_exclusao IS NOT NULL AND NOT f.mei`); n == 0 {
		t.Fatal("a amostra deveria ter ex-MEI (desenquadrado)")
	}
	var excluido string
	if err := poolTeste.QueryRow(ctx, `SELECT cnpj FROM prospec_amostra.base_ativa WHERE simples_exclusao IS NOT NULL AND NOT pf ORDER BY id LIMIT 1`).Scan(&excluido); err != nil {
		t.Fatal(err)
	}
	if x, err := s.Empresa(ctx, excluido, false); err != nil || x.SimplesExclusao == nil || x.SimplesOpcao == nil || x.Simples {
		t.Fatalf("excluído do Simples: %+v %v", x, err)
	}

	// em lote, cada empresa leva os seus (duas da mesma raiz dividem as filiais)
	d, err := s.Detalhar(ctx, []string{cnpj, e.Filiais[0].CNPJ, cnpjMEI}, true)
	if err != nil || len(d.Itens) != 3 || d.Itens[1].FiliaisTotal != total || len(d.Itens[2].Filiais) == 0 || d.Itens[2].Filiais[0].CNPJ[:8] != cnpjMEI[:8] {
		t.Fatalf("detalhes em lote: %v", err)
	}
	// quitou: sem dívida hoje, com dívida num trimestre anterior
	var quitou string
	if err := poolTeste.QueryRow(ctx, `SELECT h.cnpj FROM prospec_amostra.divida_hist h WHERE NOT EXISTS (SELECT 1 FROM prospec_amostra.divida d WHERE d.cnpj = h.cnpj) ORDER BY h.cnpj LIMIT 1`).Scan(&quitou); err != nil {
		t.Fatal(err)
	}
	q, err := s.Empresa(ctx, quitou, true)
	if err != nil || q.Divida != nil || len(q.DividasHistorico) != 4 || q.DividasHistorico[3].Total != 0 || q.DividasHistorico[0].Total == 0 {
		t.Fatalf("dívida quitada: %+v %v", q.DividasHistorico, err)
	}
}

func TestEstatisticasDaBase(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	e, err := s.Estatisticas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e.EmpresasAtivas != contarSQL(t, "true") || e.EmpresasComDivida != contarSQL(t, "b.tem_divida") || e.Socios == 0 || e.DividaTotal <= 0 {
		t.Fatalf("números: %+v", e)
	}
	soma := consultarTexto(t, `SELECT sum(total)::text FROM prospec_amostra.divida`)
	if strconv.FormatFloat(e.DividaTotal, 'f', 2, 64) != soma {
		t.Fatalf("divida_total = %v, SQL %s", e.DividaTotal, soma)
	}
	if e.ReferenciaCNPJ == nil || *e.ReferenciaCNPJ != "2026-11" || e.ReferenciaPGFN == nil || *e.ReferenciaPGFN != "2026-T3" || e.AtualizadaEm == nil {
		t.Fatalf("referências: %+v", e)
	}
	// a amostra registra uma base anterior inventada: há variação, e positiva
	// (a anterior não tem as aberturas recentes)
	v := e.Variacao
	if v.EmpresasAtivas == nil || *v.EmpresasAtivas <= 0 || v.Socios == nil || v.EmpresasComDivida == nil {
		t.Fatalf("variação: %+v", v)
	}
	var anterior int64
	if err := poolTeste.QueryRow(ctx, `SELECT empresas_ativas FROM bases WHERE esquema = 'prospec_amostra' AND versao LIKE 'amostra-anterior-%'`).Scan(&anterior); err != nil {
		t.Fatal(err)
	}
	esperado := float64(int64(float64(e.EmpresasAtivas-anterior)/float64(anterior)*10000+0.5)) / 100
	if *v.EmpresasAtivas != esperado {
		t.Fatalf("variação das empresas = %v, esperado %v", *v.EmpresasAtivas, esperado)
	}
	if variacao(10, nil) != nil || variacao(10, ptr(int64(0))) != nil || *variacao(110, ptr(int64(100))) != 10 || *variacao(2, ptr(int64(3))) != -33.33 {
		t.Fatal("variacao()")
	}
}

func ptr[T any](v T) *T { return &v }

func consultarTexto(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var v string
	if err := poolTeste.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

// Base construída pela versão anterior (EstruturaFiltros, sem os campos da
// ficha): tudo o que já existia continua, os campos novos saem nulos ou
// vazios, as parciais novas de e-mail ficam nulas e as estatísticas somam a
// dívida.
func TestEsquemaAnteriorAFicha(t *testing.T) {
	servico(t)
	ctx := context.Background()
	linhas, err := poolTeste.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'prospec_amostra'`)
	if err != nil {
		t.Fatal(err)
	}
	var tabelas []string
	for linhas.Next() {
		var n string
		if err := linhas.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tabelas = append(tabelas, n)
	}
	linhas.Close()
	comandos := []string{`DROP SCHEMA IF EXISTS prospec_v2 CASCADE`, `CREATE SCHEMA prospec_v2`}
	for _, n := range tabelas {
		if n == "regime_ano" || n == "divida_hist" || n == "divida_trimestre" {
			continue
		}
		comandos = append(comandos, fmt.Sprintf(`CREATE TABLE prospec_v2.%[1]s AS TABLE prospec_amostra.%[1]s`, n))
	}
	comandos = append(comandos,
		`ALTER TABLE prospec_v2.base_ativa DROP COLUMN mei_opcao, DROP COLUMN mei_exclusao`,
		`ALTER TABLE prospec_v2.socio DROP COLUMN faixa_etaria`,
		`ALTER TABLE prospec_v2.meta DROP COLUMN divida_total`,
		`UPDATE prospec_v2.meta SET estrutura = 2, versao = 'v2-legado'`)
	for _, c := range comandos {
		if _, err := poolTeste.Exec(ctx, c); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	defer poolTeste.Exec(context.WithoutCancel(ctx), `DROP SCHEMA IF EXISTS prospec_v2 CASCADE`) //nolint:errcheck

	s := Novo(poolTeste, "prospec_v2", false)
	r, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}})
	if err != nil || r.Parciais.ComFixo == nil || r.Parciais.ComEmailCorporativo != nil || r.Parciais.ComEmailPessoal != nil {
		t.Fatalf("parciais no esquema anterior: %+v %v", r, err)
	}
	if r, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}, AberturaDe: "2001-01-01"}); err != nil || r.Parciais.ComFixo == nil || r.Parciais.ComEmailPessoal != nil {
		t.Fatalf("parciais na tabela de busca do esquema anterior: %+v %v", r, err)
	}
	// e-mail pessoal ainda não é sinal dos cubos: vai para a tabela de busca
	if r, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}, EmailTipo: EmailPessoal}); err != nil || r.Total != contarSQL(t, `b.uf = 'CE' AND b.email_pessoal AND NOT b.pf`) {
		t.Fatalf("email_tipo no esquema anterior: %+v %v", r, err)
	}
	if r, err := s.Contar(ctx, Filtros{UFs: []string{"CE"}, CnaePrefixos: []string{"G"}}); err != nil || r.Total == 0 {
		t.Fatalf("seção no esquema anterior: %+v %v", r, err)
	}
	var cnpj string
	if err := poolTeste.QueryRow(ctx, `SELECT f.cnpj FROM prospec_v2.base_ativa f JOIN prospec_v2.divida USING (cnpj) WHERE NOT f.pf AND f.simples_opcao IS NOT NULL ORDER BY f.id LIMIT 1`).Scan(&cnpj); err != nil {
		t.Fatal(err)
	}
	e, err := s.Empresa(ctx, cnpj, false)
	if err != nil {
		t.Fatal(err)
	}
	if e.MeiOpcao != nil || e.MeiExclusao != nil || e.SimplesOpcao == nil || len(e.RegimesHistorico) != 0 || len(e.DividasHistorico) != 0 ||
		e.RegimesHistorico == nil || e.DividasHistorico == nil || len(e.Filiais) == 0 || e.FiliaisTotal == 0 || e.Regime == nil {
		t.Fatalf("ficha no esquema anterior: %+v", e)
	}
	for _, so := range e.Socios {
		if so.FaixaEtaria != nil {
			t.Fatalf("faixa etária no esquema anterior: %+v", so)
		}
	}
	est, err := s.Estatisticas(ctx)
	if err != nil || est.DividaTotal <= 0 || est.EmpresasAtivas == 0 {
		t.Fatalf("estatísticas no esquema anterior: %+v %v", est, err)
	}
	if est.Variacao.EmpresasAtivas != nil {
		t.Fatalf("sem base anterior registrada para o esquema: %+v", est.Variacao)
	}
}
