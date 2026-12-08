package carga

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/armando-couto/crm-ia/dados/internal/banco"
	"github.com/armando-couto/crm-ia/dados/internal/config"
	"github.com/armando-couto/crm-ia/dados/internal/testebanco"
	"github.com/armando-couto/crm-ia/dados/internal/texto"
)

const (
	cabecalhoLucroInteg  = "ano,cnpj,cnpj_da_scp,forma_de_tributacao,quantidade_de_escrituracoes"
	cabecalhoImunesInteg = "cnpj|razao_social|cod_scp|dt_ini|dt_fin|forma_trib|cod_tipo_entidade|tipo_entidade|sit_especial|cnae|cod_nat|f0000_ano"
)

func cnpjMascarado(basico string) string {
	c := basico + "0001" + texto.DVCNPJ(basico+"0001")
	return c[:2] + "." + c[2:5] + "." + c[5:8] + "/" + c[8:12] + "-" + c[12:]
}

// publicarRegimes sobe os quatro zips do compartilhamento dos regimes.
// presumido5 troca o regime declarado da raiz 5 (para a segunda publicação).
func publicarRegimes(t *testing.T, f *fontes, presumido5 bool) {
	t.Helper()
	lucroReal := cabecalhoLucroInteg + "\r\n" +
		"2024," + cnpjMascarado("00000002") + ",0,LUCRO REAL,1\r\n" + // excluída do Simples em 2025: vale a exclusão
		"2023," + cnpjMascarado("00000005") + ",0,LUCRO REAL,1\r\n" + // empate em 2023: vence o menor código (real)
		"2024," + cnpjMascarado("00000005") + ",24877814000177,LUCRO REAL,1\r\n" // SCP: ignorada
	presumido := cabecalhoLucroInteg + "\n" +
		"2014," + cnpjMascarado("00000001") + ",0,LUCRO PRESUMIDO,1\n" + // optante desde 2015: vale o Simples
		"2022," + cnpjMascarado("00000002") + ",0,LUCRO PRESUMIDO,1\n" + // ano antigo: perde para 2024
		"2023," + cnpjMascarado("00000005") + ",0,LUCRO PRESUMIDO,1\n"
	if presumido5 {
		presumido += "2025," + cnpjMascarado("00000005") + ",0,LUCRO PRESUMIDO,1\n"
	}
	arbitrado := cabecalhoLucroInteg + "\n2021," + cnpjMascarado("00000002") + ",0,LUCRO ARBITRADO,1\n"
	imunes := cabecalhoImunesInteg + "\n" +
		cnpjMascarado("00000003") + `|EMPRESA "BAIXADA|LTDA"|0|01/01/2024|31/12/2024|IMUNE DE IRPJ|4|ASSOCIACAO CIVIL|NORMAL|9491000|3220|2024` + "\n"
	f.publicar("/regimes/entidades-lucro-real.zip", zipCom(t, map[string]string{"Lucro Real 2023.csv": lucroReal}))
	f.publicar("/regimes/entidades-lucro-presumido.zip", zipCom(t, map[string]string{"Lucro Presumido.csv": presumido}))
	f.publicar("/regimes/entidades-lucro-arbitrado.zip", zipCom(t, map[string]string{"Lucro Arbitrado.csv": arbitrado}))
	f.publicar("/regimes/entidades-imunes-e-isentas.zip", zipCom(t, map[string]string{"Imunes e Isentas 2023-2024.csv": imunes}))
	// dicionários e outros arquivos do compartilhamento ficam de fora
	f.publicar("/regimes/dicionario-lucro-real.csv", []byte("campo;descricao\n"))
}

// regimesDaBusca resume o regime de cada estabelecimento ativo, na ordem do CNPJ.
func regimesDaBusca(t *testing.T, ctx context.Context, url string) string {
	t.Helper()
	pool, err := banco.Conectar(ctx, url, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	return consultar[string](t, pool, `SELECT string_agg(f.cnpj || '=' || coalesce(b.regime::text, '-'), ' ' ORDER BY f.cnpj)
FROM prospec.busca b JOIN prospec.base_ativa f USING (id)`)
}

// Regimes tributários no ciclo de carga: entram junto com a primeira base,
// sobrevivem à reconstrução de um esquema antigo, uma publicação quebrada
// não impede o mês novo do CNPJ e a publicação consertada é posta em uso
// sem baixar a Receita de novo.
func TestCicloDosRegimesTributarios(t *testing.T) {
	if urlBancoTeste == "" {
		t.Skip("sem PostgreSQL de teste (CRMIA_TEST_PG)")
	}
	url, ok := testebanco.Criar("crmia_test_dados_regimes")
	if !ok {
		t.Skip("sem PostgreSQL de teste")
	}
	ctx := context.Background()
	pool, err := banco.Conectar(ctx, url, 4, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := banco.Migrar(ctx, pool); err != nil {
		t.Fatal(err)
	}

	f := &fontes{arquivos: map[string][]byte{}, versoes: map[string]int{}, gets: map[string]int{}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	publicarMes(t, f, "2026-11", estab0Padrao())
	publicarTrimestre(t, f, "2026_trimestre_03", map[string]string{})
	publicarRegimes(t, f, false)

	dir := t.TempDir()
	cfg := config.Config{DatabaseURL: url, CNPJURL: srv.URL + "/cnpj/", PGFNURL: srv.URL + "/pgfn/", DirTrabalho: dir,
		RegimesURL: srv.URL + "/regimes/", RegimesURLFixa: true,
		Conexoes: 2, EspacoEntreRequisicoes: time.Millisecond, DiscoBancoGB: 70, EsperaPublicacao: 0}
	s := Novo(cfg)
	s.Cliente = clienteDeTeste()
	s.MinimoTrabalho, s.MinimoTrabalhoPGFN = 0, 0

	// 1. primeira listagem do CNPJ: os regimes já entram, a base espera
	if err := s.Executar(ctx, FonteTudo); !errors.Is(err, ErrAguardando) {
		t.Fatalf("primeira execução: %v", err)
	}
	refRegimes := consultar[string](t, pool, `SELECT referencia FROM regime.meta`)
	if !strings.HasPrefix(refRegimes, "2026-11-16.") {
		t.Fatalf("referência dos regimes = %q", refRegimes)
	}
	// uma linha por raiz e ano (histórico), empate no ano pelo menor código; SCP fora
	if r := consultar[string](t, pool, `SELECT string_agg(cnpj_basico || ':' || ano || ':' || regime, ' ' ORDER BY cnpj_basico, ano) FROM regime.regime`); r != "00000001:2014:5 00000002:2021:6 00000002:2022:5 00000002:2024:4 00000003:2024:7 00000005:2023:4" {
		t.Fatalf("regime.regime = %s", r)
	}
	if f.gets["/regimes/dicionario-lucro-real.csv"] != 0 {
		t.Fatal("o dicionário não é um dos zips dos regimes")
	}

	// 2. segunda listagem: a base nasce com os regimes
	if err := s.Executar(ctx, FonteTudo); err != nil {
		t.Fatalf("segunda execução: %v", err)
	}
	esperado := cnpjDe("00000001", "0001") + "=1 " + cnpjDe("00000001", "0002") + "=1 " + // optante desde 2015, ECF de 2014
		cnpjDe("00000002", "0001") + "=2 " + // ECF de 2024, excluída do Simples em 2025
		cnpjDe("00000004", "0001") + "=1 " + // MEI sem ECF
		cnpjDe("00000005", "0001") + "=4" // excluída em 2020, ECF de 2023
	if r := regimesDaBusca(t, ctx, url); r != esperado {
		t.Fatalf("regimes na busca:\n%s\nesperado:\n%s", r, esperado)
	}
	if m := consultar[string](t, pool, `SELECT referencia_regimes || '|' || estrutura FROM prospec.meta`); m != refRegimes+"|"+strconv.Itoa(EstruturaServico) {
		t.Fatalf("meta = %s", m)
	}
	if existe := consultar[bool](t, pool, `SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'carga')`); existe {
		t.Fatal("o esquema de carga deveria ter sido apagado")
	}
	if n := consultar[int](t, pool, `SELECT count(*) FROM carga_arquivos`); n != 0 {
		t.Fatalf("controle de arquivos com %d linhas", n)
	}
	if sobras, _ := os.ReadDir(dir); len(sobras) != 0 {
		t.Fatalf("zips deveriam ter sido apagados: %v", sobras)
	}
	getsRegimes := f.gets["/regimes/entidades-lucro-real.zip"]
	if getsRegimes != 1 {
		t.Fatalf("lucro real baixado %d vezes", getsRegimes)
	}

	// 3. esquema construído por uma versão anterior (sem a estrutura nova):
	// reconstrói a partir da base em uso, sem baixar nada
	if _, err := pool.Exec(ctx, `ALTER TABLE prospec.meta DROP COLUMN estrutura`); err != nil {
		t.Fatal(err)
	}
	versao := consultar[string](t, pool, `SELECT versao FROM prospec.meta`)
	getsEmpresas := f.gets["/cnpj/2026-11/Empresas0.zip"]
	if err := s.Executar(ctx, FonteTudo); err != nil {
		t.Fatalf("reconstrução: %v", err)
	}
	if m := consultar[string](t, pool, `SELECT referencia_cnpj || '|' || estrutura FROM prospec.meta`); m != "2026-11|"+strconv.Itoa(EstruturaServico) {
		t.Fatalf("meta depois da reconstrução = %s", m)
	}
	if consultar[string](t, pool, `SELECT versao FROM prospec.meta`) == versao {
		t.Fatal("a reconstrução tem de trocar a versão")
	}
	if f.gets["/cnpj/2026-11/Empresas0.zip"] != getsEmpresas || f.gets["/regimes/entidades-lucro-real.zip"] != getsRegimes {
		t.Fatalf("nada deveria ter sido baixado: %v", f.gets)
	}
	if r := regimesDaBusca(t, ctx, url); r != esperado {
		t.Fatalf("regimes depois da reconstrução = %s", r)
	}
	if sit, _ := Situacao(ctx, pool); sit.Estado != "ociosa" || !strings.Contains(sit.Etapa, "filtros novos") {
		t.Fatalf("situação = %+v", sit)
	}

	// 4. publicação dos regimes quebrada e mês novo do CNPJ: o CNPJ entra,
	// os regimes anteriores continuam em uso e a falha vira aviso
	f.publicar("/regimes/entidades-lucro-presumido.zip", []byte("isto não é um zip"))
	publicarMes(t, f, "2026-12", estab0Padrao()+estabelecimento("00000006", "0001", "02", "6201501", "", "SP", "7107", "11", "45671234", ""))
	if err := s.Executar(ctx, FonteTudo); !errors.Is(err, ErrAguardando) {
		t.Fatalf("mês novo, primeira listagem: %v", err)
	}
	if err := s.Executar(ctx, FonteTudo); err != nil {
		t.Fatalf("mês novo com regimes quebrados: %v", err)
	}
	if m := consultar[string](t, pool, `SELECT referencia_cnpj || '|' || referencia_regimes || '|' || empresas FROM prospec.meta`); m != "2026-12|"+refRegimes+"|6" {
		t.Fatalf("meta com regimes quebrados = %s", m)
	}
	sit, _ := Situacao(ctx, pool)
	if sit.Estado != "ociosa" || !strings.Contains(sit.Etapa, "regimes tributários não carregados") {
		t.Fatalf("situação com regimes quebrados = %+v", sit)
	}
	if r := regimesDaBusca(t, ctx, url); r != esperado+" "+cnpjDe("00000006", "0001")+"=3" {
		t.Fatalf("regimes com a publicação quebrada = %s", r)
	}

	// 5. a Receita conserta os regimes: entram sem baixar o CNPJ de novo
	publicarRegimes(t, f, true)
	getsEmpresas = f.gets["/cnpj/2026-12/Empresas0.zip"]
	if err := s.Executar(ctx, FonteRegimes); err != nil {
		t.Fatalf("regimes consertados: %v", err)
	}
	novaRef := consultar[string](t, pool, `SELECT referencia_regimes FROM prospec.meta`)
	if novaRef == refRegimes || novaRef != consultar[string](t, pool, `SELECT referencia FROM regime.meta`) {
		t.Fatalf("referência dos regimes depois do conserto = %s (antes %s)", novaRef, refRegimes)
	}
	if f.gets["/cnpj/2026-12/Empresas0.zip"] != getsEmpresas {
		t.Fatal("o CNPJ não pode ser baixado de novo quando só os regimes mudaram")
	}
	// raiz 5: presumido de 2025 é mais novo que a exclusão do Simples em 2020
	if r := regimesDaBusca(t, ctx, url); !strings.Contains(r, cnpjDe("00000005", "0001")+"=5") {
		t.Fatalf("regimes depois do conserto = %s", r)
	}
	if n := consultar[int](t, pool, `SELECT count(*) FROM carga_arquivos`); n != 0 {
		t.Fatalf("controle de arquivos com %d linhas depois do conserto", n)
	}
	if sobras, _ := os.ReadDir(dir); len(sobras) != 0 {
		t.Fatalf("zips deveriam ter sido apagados: %v", sobras)
	}
	// histórico por ano na base: todos os anos de cada raiz ativa
	if r := consultar[string](t, pool, `SELECT string_agg(cnpj_basico || ':' || ano || ':' || regime, ' ' ORDER BY cnpj_basico, ano) FROM prospec.regime_ano`); r != "00000001:2014:5 00000002:2021:6 00000002:2022:5 00000002:2024:4 00000005:2023:4 00000005:2025:5" {
		t.Fatalf("prospec.regime_ano = %s", r)
	}

	// 6. regimes gravados pela versão anterior (só o ano mais recente, sem a
	// marca de histórico): a mesma publicação é baixada de novo e a base é
	// reconstruída com o histórico, sem baixar o CNPJ
	if _, err := pool.Exec(ctx, `UPDATE regime.meta SET historico = false; DELETE FROM regime.regime r WHERE ano < (SELECT max(ano) FROM regime.regime x WHERE x.cnpj_basico = r.cnpj_basico)`); err != nil {
		t.Fatal(err)
	}
	getsReal := f.gets["/regimes/entidades-lucro-real.zip"]
	if err := s.Executar(ctx, FonteRegimes); err != nil {
		t.Fatalf("regimes sem histórico: %v", err)
	}
	if f.gets["/regimes/entidades-lucro-real.zip"] != getsReal+1 || f.gets["/cnpj/2026-12/Empresas0.zip"] != getsEmpresas {
		t.Fatalf("esperado baixar de novo só os regimes: %v", f.gets)
	}
	if r := consultar[string](t, pool, `SELECT referencia || '|' || historico FROM regime.meta`); r != novaRef+"|true" {
		t.Fatalf("regime.meta depois de refazer o histórico = %s", r)
	}
	if n := consultar[int](t, pool, `SELECT count(*) FROM prospec.regime_ano WHERE cnpj_basico = '00000002'`); n != 3 {
		t.Fatalf("anos da raiz 2 depois de refazer o histórico = %d", n)
	}
	// com o histórico em dia, a mesma publicação não é baixada de novo
	if err := s.Executar(ctx, FonteRegimes); err != nil {
		t.Fatal(err)
	}
	if f.gets["/regimes/entidades-lucro-real.zip"] != getsReal+1 {
		t.Fatalf("a publicação dos regimes não deveria ser baixada de novo: %v", f.gets)
	}
}
