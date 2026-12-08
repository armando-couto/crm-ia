package carga

import (
	"context"
	"fmt"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/banco"
	"github.com/armando-couto/crm-ia/dados/internal/testebanco"
)

// Histórico da dívida ativa: idempotente, acrescenta um retrato por
// trimestre e guarda só os MaximoTrimestresPGFN mais recentes. Registro das
// bases: sem a tabela de controle não faz nada; com meta antiga, soma a
// dívida.
func TestHistoricoDaPGFNERegistroDasBases(t *testing.T) {
	if urlBancoTeste == "" {
		t.Skip("sem PostgreSQL de teste (CRMIA_TEST_PG)")
	}
	url, ok := testebanco.Criar("crmia_test_dados_historico")
	if !ok {
		t.Skip("sem PostgreSQL de teste")
	}
	ctx := context.Background()
	pool, err := banco.Conectar(ctx, url, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()

	// sem a dívida carregada: nada a fazer
	if err := GuardarHistoricoPGFN(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if err := executar(ctx, conn,
		`CREATE SCHEMA pgfn`,
		`CREATE TABLE pgfn.meta (referencia text NOT NULL, carregada_em timestamptz NOT NULL DEFAULT now())`,
		`INSERT INTO pgfn.meta (referencia) VALUES ('2026-T1')`,
		`CREATE TABLE pgfn.divida (cnpj text PRIMARY KEY, total numeric(18,2), inscricoes int)`,
		`INSERT INTO pgfn.divida VALUES ('00000001000191', 100.50, 2), ('00000002000101', 10.00, 1)`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // a segunda chamada não muda nada
		if err := GuardarHistoricoPGFN(ctx, conn); err != nil {
			t.Fatal(err)
		}
	}
	if r := consultar[string](t, pool, `SELECT string_agg(referencia || ':' || devedores || ':' || total, ' ') FROM pgfn.trimestres`); r != "2026-T1:2:110.50" {
		t.Fatalf("trimestres = %s", r)
	}
	if n := consultar[int](t, pool, `SELECT count(*) FROM pgfn.historico`); n != 2 {
		t.Fatalf("pgfn.historico com %d linhas", n)
	}

	// 20 trimestres antigos já guardados: o trimestre novo empurra o mais antigo para fora
	for ano := 2021; ano <= 2025; ano++ {
		for tri := 1; tri <= 4; tri++ {
			ref := fmt.Sprintf("%d-T%d", ano, tri)
			if err := executar(ctx, conn,
				fmt.Sprintf(`INSERT INTO pgfn.trimestres (referencia, devedores, total) VALUES ('%s', 1, 1) ON CONFLICT DO NOTHING`, ref),
				fmt.Sprintf(`INSERT INTO pgfn.historico VALUES ('%s', '00000001000191', 1, 1) ON CONFLICT DO NOTHING`, ref)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := executar(ctx, conn, `UPDATE pgfn.meta SET referencia = '2026-T2'`, `UPDATE pgfn.divida SET total = total * 2`); err != nil {
		t.Fatal(err)
	}
	if err := GuardarHistoricoPGFN(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if r := consultar[string](t, pool, `SELECT count(*) || '|' || min(referencia) || '|' || max(referencia) FROM pgfn.trimestres`); r != fmt.Sprintf("%d|2021-T3|2026-T2", MaximoTrimestresPGFN) {
		t.Fatalf("trimestres guardados = %s", r)
	}
	if n := consultar[int](t, pool, `SELECT count(*) FROM pgfn.historico WHERE referencia < '2021-T3'`); n != 0 {
		t.Fatalf("retratos de trimestres apagados ficaram: %d", n)
	}
	if r := consultar[string](t, pool, `SELECT string_agg(referencia || ':' || total, ' ' ORDER BY referencia) FROM pgfn.historico WHERE cnpj = '00000001000191' AND referencia >= '2026'`); r != "2026-T1:100.50 2026-T2:201.00" {
		t.Fatalf("retratos da raiz 1 = %s", r)
	}

	// registro das bases: sem a tabela de controle, nada; com ela, a meta
	// antiga (sem divida_total) tem a dívida somada
	if err := executar(ctx, conn,
		`CREATE SCHEMA prospec`,
		`CREATE TABLE prospec.meta (versao text, referencia_cnpj text, referencia_pgfn text, empresas bigint, socios bigint, devedores bigint,
  atualizada_em timestamptz, amostra boolean, ufs text[], estatisticas jsonb)`,
		`INSERT INTO prospec.meta VALUES ('v1', '2026-10', '2026-T1', 10, 4, 2, now(), false, '{}', '{}')`,
		`CREATE TABLE prospec.divida AS SELECT cnpj, total FROM pgfn.divida`); err != nil {
		t.Fatal(err)
	}
	if err := RegistrarBase(ctx, conn, EsquemaServico); err != nil {
		t.Fatalf("sem a tabela de controle: %v", err)
	}
	if err := banco.Migrar(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := RegistrarBase(ctx, conn, EsquemaServico); err != nil {
			t.Fatal(err)
		}
	}
	if r := consultar[string](t, pool, `SELECT string_agg(versao || '|' || empresas_ativas || '|' || divida_total || '|' || referencia_regimes, ' ') FROM bases`); r != "v1|10|221.00|" {
		t.Fatalf("bases = %s", r)
	}
}
