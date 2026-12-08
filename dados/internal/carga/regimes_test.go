package carga

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Cabeçalhos exatamente como a Receita publica (conferidos em 08/12/2026).
const (
	cabecalhoLucro   = "ano,cnpj,cnpj_da_scp,forma_de_tributacao,quantidade_de_escrituracoes"
	cabecalhoImunes  = "cnpj|razao_social|cod_scp|dt_ini|dt_fin|forma_trib|cod_tipo_entidade|tipo_entidade|sit_especial|cnae|cod_nat|f0000_ano"
	linhaImuneModelo = "|0|01/01/2020|31/12/2020|IMUNE DE IRPJ|4|ASSOCIACAO CIVIL|NORMAL (SEM OCORRENCIA DE SITUACAO ESPECIAL OU EVENTO)|9491000|3220|2020"
)

// zipRegimes monta um zip com vários membros, sem conversão de codificação
// (os CSVs dos regimes vêm em ASCII/UTF-8).
func zipRegimes(t *testing.T, membros map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, n := range []string{"a.csv", "b.csv", "c.csv", "Lucro Real.csv", "Lucro Presumido 2023.csv", "Lucro Presumido 2024.csv", "Lucro Arbitrado.csv",
		"imunes-e-isentas-2023-2024.csv", "imunes-e-isentas-2025.csv"} {
		conteudo, ok := membros[n]
		if !ok {
			continue
		}
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(conteudo))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTipoZipERegimeDaForma(t *testing.T) {
	casos := map[string]int16{
		"entidades-lucro-real.zip": RegimeLucroReal, "entidades-lucro-presumido.zip": RegimeLucroPresumido,
		"entidades-lucro-arbitrado.zip": RegimeLucroArbitrado, "entidades-imunes-e-isentas.zip": RegimeImuneIsenta,
		"entidades-lucro-real-dicionario.csv": 0, "renuncia-irpj-csll-ecf.csv": 0, "outro.zip": 0,
	}
	for nome, esperado := range casos {
		if g := TipoZipRegimes(nome); g != esperado {
			t.Errorf("TipoZipRegimes(%q) = %d, esperado %d", nome, g, esperado)
		}
	}
	// forma mista no arquivo do presumido vale presumido; no de imunes vale o texto
	if regimeDaForma(RegimeLucroPresumido, "LUCRO PRESUMIDO/REAL") != RegimeLucroPresumido ||
		regimeDaForma(RegimeImuneIsenta, "ISENTO DO IRPJ") != RegimeImuneIsenta ||
		regimeDaForma(RegimeImuneIsenta, "IMUNE DE IRPJ") != RegimeImuneIsenta ||
		regimeDaForma(RegimeImuneIsenta, "Lucro Real") != RegimeLucroReal ||
		regimeDaForma(0, "LUCRO ARBITRADO") != RegimeLucroArbitrado ||
		regimeDaForma(RegimeImuneIsenta, "OUTRA") != 0 || regimeDaForma(RegimeLucroReal, "") != 0 {
		t.Fatal("regimeDaForma")
	}
	for cod, nome := range NomesRegime {
		if cod < 1 || cod > 7 || nome == "" {
			t.Fatalf("código %d", cod)
		}
	}
}

func TestCabecalhoELinhaDosRegimes(t *testing.T) {
	lucro, err := lerCabecalhoRegimes(cabecalhoLucro + "\r\n")
	if err != nil || lucro.sep != "," || lucro.razao != -1 {
		t.Fatalf("cabeçalho do lucro: %+v %v", lucro, err)
	}
	imunes, err := lerCabecalhoRegimes("\ufeff" + cabecalhoImunes + "\n")
	if err != nil || imunes.sep != "|" || imunes.razao != 1 || !imunes.doFimAno || !imunes.doFimForma || !imunes.doFimSCP {
		t.Fatalf("cabeçalho dos imunes: %+v %v", imunes, err)
	}
	if _, err := lerCabecalhoRegimes("cnpj;ano;forma"); err == nil {
		t.Fatal("cabeçalho sem as colunas esperadas")
	}

	casos := []struct {
		cab           cabecalhoRegimes
		tipo          int16
		linha         string
		basico        string
		ano           int
		regime        int16
		rejeitada     bool
		ignoradaSemEr bool
	}{
		{lucro, RegimeLucroReal, "2024,00.000.000/0001-91,0,LUCRO REAL,1", "00000000", 2024, RegimeLucroReal, false, false},
		{lucro, RegimeLucroReal, "2023,00.000.001/0001-36,0,LUCRO PRESUMIDO/REAL,2", "00000001", 2023, RegimeLucroReal, false, false},
		{lucro, RegimeLucroPresumido, "2021,12.ABC.345/01DE-35,0,LUCRO PRESUMIDO,1", "12ABC345", 2021, RegimeLucroPresumido, false, false},
		{lucro, RegimeLucroPresumido, "2021,00.000.006,0,LUCRO PRESUMIDO,1", "00000006", 2021, RegimeLucroPresumido, false, false},
		// escrituração de SCP: ignorada sem contar como erro
		{lucro, RegimeLucroReal, "2024,24.877.860/0001-76,24877814000177,LUCRO REAL,1", "", 0, 0, false, true},
		{lucro, RegimeLucroReal, "2024,00.000.000/0001-91,0,LUCRO REAL", "", 0, 0, true, false},
		{lucro, RegimeLucroReal, "2024,00.000.000/0001-91,0,LUCRO REAL,1,extra", "", 0, 0, true, false},
		{lucro, RegimeLucroReal, "20x4,00.000.000/0001-91,0,LUCRO REAL,1", "", 0, 0, true, false},
		{lucro, RegimeLucroReal, "2024,123,0,LUCRO REAL,1", "", 0, 0, true, false},
		{imunes, RegimeImuneIsenta, "20.314.256/0001-80|ASSOCIACAO EXEMPLO" + linhaImuneModelo, "20314256", 2020, RegimeImuneIsenta, false, false},
		// razão social com o separador e com aspas: as colunas depois dela contam do fim
		{imunes, RegimeImuneIsenta, `11.316.460/0001-40|INSTITUTO "A|B" EXEMPLO` + strings.Replace(linhaImuneModelo, "IMUNE DE IRPJ", "ISENTO DO IRPJ", 1), "11316460", 2020, RegimeImuneIsenta, false, false},
		{imunes, RegimeImuneIsenta, "20.314.256/0001-80|SCP EXEMPLO" + strings.Replace(linhaImuneModelo, "|0|", "|12345678000199|", 1), "", 0, 0, false, true},
		{imunes, RegimeImuneIsenta, "20.314.256/0001-80|CURTA|0|2020", "", 0, 0, true, false},
	}
	for _, c := range casos {
		b, ano, regime, motivo := c.cab.linha(c.linha, c.tipo)
		switch {
		case c.rejeitada:
			if b != "" || motivo == "" {
				t.Errorf("%q deveria ser rejeitada: %q %d %d %q", c.linha, b, ano, regime, motivo)
			}
		case c.ignoradaSemEr:
			if b != "" || motivo != "" {
				t.Errorf("%q deveria ser ignorada sem erro: %q %q", c.linha, b, motivo)
			}
		case b != c.basico || ano != c.ano || regime != c.regime:
			t.Errorf("%q = %q %d %d (%q), esperado %q %d %d", c.linha, b, ano, regime, motivo, c.basico, c.ano, c.regime)
		}
	}
}

func TestCarregarZipRegimesComVariosMembros(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "entidades-lucro-presumido.zip")
	dados := zipRegimes(t, map[string]string{
		// CRLF num membro, LF no outro, linha em branco e NUL no meio
		"Lucro Presumido 2023.csv": cabecalhoLucro + "\r\n2023,00.000.001/0001-36,0,LUCRO PRESUMIDO,1\r\n\r\n2023,00.000.002/0001-17,0,LUCRO PRESUMIDO/REAL,1\r\n",
		"Lucro Presumido 2024.csv": cabecalhoLucro + "\n2024,00.000.001/0001-36,0,LUCRO PRESUMIDO,1\n2024,00.000.\x00003/0001-06,0,LUCRO PRESUMIDO,1",
	})
	if err := os.WriteFile(caminho, dados, 0o644); err != nil {
		t.Fatal(err)
	}
	b := &bancoFalso{}
	est, err := CarregarZipRegimes(context.Background(), b, "carga", caminho)
	if err != nil {
		t.Fatal(err)
	}
	if est.Lidas != 4 || est.Gravadas != 4 || est.Rejeitadas != 0 || est.NULs != 1 {
		t.Fatalf("estatísticas: %+v", est)
	}
	linhas := b.linhas["regimes"]
	vistos := map[string]bool{}
	for _, l := range linhas {
		if l["arq"] != "entidades-lucro-presumido" || l["regime"] != "5" {
			t.Fatalf("linha: %v", l)
		}
		vistos[l["cnpj_basico"].(string)+"/"+l["ano"].(string)] = true
	}
	for _, k := range []string{"00000001/2023", "00000002/2023", "00000001/2024", "00000003/2024"} {
		if !vistos[k] {
			t.Fatalf("faltou %s: %v", k, linhas)
		}
	}
	if len(b.execs) != 1 || !strings.Contains(b.execs[0], "DELETE FROM carga.regimes WHERE arq") {
		t.Fatalf("a retomada apaga as linhas do arquivo antes: %v", b.execs)
	}

	// cabeçalho fora do leiaute aborta o arquivo inteiro
	quebrado := filepath.Join(dir, "entidades-lucro-real.zip")
	_ = os.WriteFile(quebrado, zipRegimes(t, map[string]string{"Lucro Real.csv": "ano;cnpj\n2024;1\n"}), 0o644)
	if _, err := CarregarZipRegimes(context.Background(), &bancoFalso{}, "carga", quebrado); err == nil || !strings.Contains(err.Error(), "cabeçalho") {
		t.Fatalf("cabeçalho inválido: %v", err)
	}
	// linhas demais fora do padrão abortam
	var ruim strings.Builder
	ruim.WriteString(cabecalhoLucro + "\n")
	for i := 0; i < 30; i++ {
		ruim.WriteString("2024,lixo,0,LUCRO REAL,1\n")
	}
	_ = os.WriteFile(quebrado, zipRegimes(t, map[string]string{"Lucro Real.csv": ruim.String()}), 0o644)
	if _, err := CarregarZipRegimes(context.Background(), &bancoFalso{}, "carga", quebrado); err == nil || !strings.Contains(err.Error(), "fora do padrão") {
		t.Fatalf("rejeitos demais: %v", err)
	}
	// zip sem CSV
	_ = os.WriteFile(quebrado, zipRegimes(t, map[string]string{}), 0o644)
	if _, err := CarregarZipRegimes(context.Background(), &bancoFalso{}, "carga", quebrado); err == nil {
		t.Fatal("zip sem CSV")
	}
}

func TestArquivosEReferenciaDosRegimes(t *testing.T) {
	arquivos := map[string]bool{"entidades-lucro-real.zip": true, "entidades-lucro-presumido.zip": true, "entidades-lucro-arbitrado.zip": true,
		"entidades-imunes-e-isentas.zip": true, "entidades-lucro-real-dicionario.csv": true, "renuncia-irpj-csll-ecf.csv": true}
	modificado := "Mon, 16 Nov 2026 10:00:23 GMT"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PROPFIND" || r.Header.Get("Depth") != "1" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var b strings.Builder
		b.WriteString(`<?xml version="1.0"?><d:multistatus xmlns:d="DAV:"><d:response><d:href>/s/</d:href><d:propstat><d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop></d:propstat></d:response>`)
		for nome := range arquivos {
			b.WriteString(`<d:response><d:href>/s/` + nome + `</d:href><d:propstat><d:prop><d:getlastmodified>` + modificado + `</d:getlastmodified><d:getcontentlength>10</d:getcontentlength><d:getetag>&quot;` + nome + `&quot;</d:getetag><d:resourcetype/></d:prop></d:propstat></d:response>`)
		}
		b.WriteString(`</d:multistatus>`)
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = w.Write([]byte(b.String()))
	}))
	defer srv.Close()
	c := clienteDeTeste()
	lista, err := c.ArquivosRegimes(context.Background(), srv.URL+"/s/")
	if err != nil || len(lista) != 4 {
		t.Fatalf("arquivos: %v %v", lista, err)
	}
	for _, a := range lista {
		if TipoZipRegimes(a.Nome) == 0 || a.URL != srv.URL+"/s/"+a.Nome || a.Tamanho != 10 || a.ETag == "" {
			t.Fatalf("arquivo: %+v", a)
		}
	}
	ref := ReferenciaRegimes(lista)
	if !strings.HasPrefix(ref, "2026-11-16.") || len(ref) != len("2026-11-16.")+8 {
		t.Fatalf("referência = %q", ref)
	}
	// outro ETag muda a referência
	lista[0].ETag = `"outro"`
	if ReferenciaRegimes(lista) == ref {
		t.Fatal("a referência tem de mudar com a listagem")
	}
	if !recente(lista, 100*365*24*time.Hour) || recente(lista, time.Minute) {
		t.Fatal("recente")
	}
	delete(arquivos, "entidades-lucro-arbitrado.zip")
	if _, err := c.ArquivosRegimes(context.Background(), srv.URL+"/s/"); err == nil || !strings.Contains(err.Error(), "lucro_arbitrado") {
		t.Fatalf("faltando um zip: %v", err)
	}
}
