package carga

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/armando-couto/crm-ia/dados/internal/texto"
)

// Regimes Tributários (Receita Federal, conjunto do CNPJ no dados.gov.br):
// um compartilhamento do Nextcloud com quatro zips, conferidos em 08/12/2026:
//
//   - entidades-lucro-real.zip, entidades-lucro-presumido.zip e
//     entidades-lucro-arbitrado.zip: CSV com cabeçalho, separador ",",
//     sem aspas, colunas ano, cnpj (com máscara), cnpj_da_scp,
//     forma_de_tributacao e quantidade_de_escrituracoes; um ou vários
//     membros por zip (o presumido tem um CSV por ano);
//   - entidades-imunes-e-isentas.zip: CSV com cabeçalho, separador "|",
//     sem escape (a razão social pode ter aspas), colunas cnpj,
//     razao_social, cod_scp, dt_ini, dt_fin, forma_trib, cod_tipo_entidade,
//     tipo_entidade, sit_especial, cnae, cod_nat e f0000_ano; um membro por
//     biênio.
//
// Cada linha é uma ECF (escrituração contábil fiscal) de um ano. Formas
// mistas ("LUCRO PRESUMIDO/REAL") aparecem em todos os arquivos que
// abrangem. A base guarda, por raiz de CNPJ, o regime de cada ano declarado
// (empate no mesmo ano: real, presumido, arbitrado, imune/isenta); o ano
// mais recente decide o regime da empresa e todos formam o histórico da
// ficha.

// FonteRegimes é a fonte dos regimes tributários em Executar e em POST
// /v1/cargas ("tudo" também a inclui).
const FonteRegimes = "regimes"

// EsquemaRegimes guarda o regime por raiz entre as cargas mensais (como o
// esquema pgfn guarda a dívida).
const EsquemaRegimes = "regime"

// Códigos do regime (smallint na tabela de busca) e o valor do contrato.
const (
	RegimeSimples         int16 = 1
	RegimeExcluidoSimples int16 = 2
	RegimeForaSimples     int16 = 3
	RegimeLucroReal       int16 = 4
	RegimeLucroPresumido  int16 = 5
	RegimeLucroArbitrado  int16 = 6
	RegimeImuneIsenta     int16 = 7
)

// NomesRegime traduz o código no valor do contrato.
var NomesRegime = map[int16]string{
	RegimeSimples: "simples", RegimeExcluidoSimples: "excluido_simples", RegimeForaSimples: "fora_simples",
	RegimeLucroReal: "lucro_real", RegimeLucroPresumido: "lucro_presumido", RegimeLucroArbitrado: "lucro_arbitrado",
	RegimeImuneIsenta: "imune_isenta",
}

// colunasRegimes são as colunas da tabela de carga dos regimes (tudo text).
var colunasRegimes = []string{"cnpj_basico", "ano", "regime"}

// ColunasRegimes devolve as colunas da tabela de carga dos regimes.
func ColunasRegimes() []string { return append([]string{}, colunasRegimes...) }

// TipoZipRegimes diz que regime um zip do compartilhamento traz, pelo nome;
// 0 quando não é um dos quatro.
func TipoZipRegimes(nome string) int16 {
	n := strings.ToLower(nome)
	switch {
	case !strings.HasSuffix(n, ".zip"):
		return 0
	case strings.Contains(n, "lucro-real") || strings.Contains(n, "lucro_real"):
		return RegimeLucroReal
	case strings.Contains(n, "lucro-presumido") || strings.Contains(n, "lucro_presumido"):
		return RegimeLucroPresumido
	case strings.Contains(n, "lucro-arbitrado") || strings.Contains(n, "lucro_arbitrado"):
		return RegimeLucroArbitrado
	case strings.Contains(n, "imune") || strings.Contains(n, "isenta"):
		return RegimeImuneIsenta
	}
	return 0
}

// regimeDaForma lê a forma de tributação de uma linha. No arquivo de um
// regime de lucro vale o regime do arquivo (formas mistas aparecem em todos
// os arquivos que abrangem); no de imunes e isentas, e em arquivo de tipo
// desconhecido, vale o texto.
func regimeDaForma(doArquivo int16, forma string) int16 {
	f := strings.ToUpper(forma)
	if f == "" {
		return 0
	}
	if doArquivo >= RegimeLucroReal && doArquivo <= RegimeLucroArbitrado {
		return doArquivo
	}
	switch {
	case strings.Contains(f, "IMUN") || strings.Contains(f, "ISENT"):
		return RegimeImuneIsenta
	case strings.Contains(f, "REAL"):
		return RegimeLucroReal
	case strings.Contains(f, "PRESUMIDO"):
		return RegimeLucroPresumido
	case strings.Contains(f, "ARBITRADO"):
		return RegimeLucroArbitrado
	}
	return 0
}

// cabecalhoRegimes localiza as colunas usadas pelo nome. Colunas depois da
// razão social são contadas do fim da linha: a razão social não tem escape e
// pode trazer o separador.
type cabecalhoRegimes struct {
	sep                            string
	campos                         int
	razao                          int // -1 quando não há
	cnpj, ano, scp, forma          int
	doFimAno, doFimForma, doFimSCP bool
}

func lerCabecalhoRegimes(linha string) (cabecalhoRegimes, error) {
	linha = strings.TrimPrefix(strings.TrimRight(linha, "\r\n"), "\ufeff")
	c := cabecalhoRegimes{sep: ",", razao: -1, cnpj: -1, ano: -1, scp: -1, forma: -1}
	if strings.Count(linha, "|") > strings.Count(linha, ",") {
		c.sep = "|"
	}
	nomes := strings.Split(linha, c.sep)
	c.campos = len(nomes)
	for i, n := range nomes {
		switch strings.ToLower(strings.TrimSpace(n)) {
		case "cnpj":
			c.cnpj = i
		case "ano", "f0000_ano":
			c.ano = i
		case "cnpj_da_scp", "cod_scp":
			c.scp = i
		case "forma_de_tributacao", "forma_trib":
			c.forma = i
		case "razao_social":
			c.razao = i
		}
	}
	if c.cnpj < 0 || c.ano < 0 || c.forma < 0 {
		return c, fmt.Errorf("cabeçalho fora do leiaute dos regimes tributários: %.200q", linha)
	}
	if c.razao >= 0 {
		if c.cnpj > c.razao {
			return c, fmt.Errorf("cabeçalho fora do leiaute dos regimes tributários (cnpj depois da razão social): %.200q", linha)
		}
		c.doFimAno, c.doFimForma, c.doFimSCP = c.ano > c.razao, c.forma > c.razao, c.scp > c.razao
	}
	return c, nil
}

func (c cabecalhoRegimes) campo(campos []string, i int, doFim bool) string {
	if i < 0 {
		return ""
	}
	if doFim {
		i = len(campos) - (c.campos - i)
	}
	return strings.TrimSpace(campos[i])
}

// linha interpreta uma linha de dados: ok=false com motivo "" para
// linha ignorada de propósito (SCP) e motivo preenchido para linha fora do
// padrão.
func (c cabecalhoRegimes) linha(l string, doArquivo int16) (basicoCNPJ string, ano int, regime int16, motivo string) {
	campos := strings.Split(l, c.sep)
	if len(campos) < c.campos || (len(campos) > c.campos && c.razao < 0) {
		return "", 0, 0, fmt.Sprintf("%d campos, esperados %d", len(campos), c.campos)
	}
	if scp := c.campo(campos, c.scp, c.doFimSCP); scp != "" && strings.Trim(scp, "0") != "" {
		return "", 0, 0, "" // escrituração de sociedade em conta de participação
	}
	cnpj := texto.NormalizarCNPJ(c.campo(campos, c.cnpj, false))
	if len(cnpj) == 14 && !texto.CNPJFormaValida(cnpj) {
		return "", 0, 0, "CNPJ inválido"
	}
	if len(cnpj) >= 8 {
		basicoCNPJ = basico(cnpj[:8])
	}
	if basicoCNPJ == "" || (len(cnpj) != 8 && len(cnpj) != 14) {
		return "", 0, 0, "CNPJ inválido"
	}
	ano, err := strconv.Atoi(c.campo(campos, c.ano, c.doFimAno))
	if err != nil || ano < 1990 || ano > 2100 {
		return "", 0, 0, "ano inválido"
	}
	regime = regimeDaForma(doArquivo, c.campo(campos, c.forma, c.doFimForma))
	if regime == 0 {
		return "", 0, 0, "forma de tributação desconhecida"
	}
	return basicoCNPJ, ano, regime, ""
}

// fonteRegimes entrega ao COPY as linhas de todos os membros de um zip.
type fonteRegimes struct {
	ctx       context.Context
	membros   []*zip.File
	doArquivo int16
	arq       string
	est       *Estatisticas

	atual   io.ReadCloser
	r       *bufio.Reader
	cab     cabecalhoRegimes
	valores []any
	err     error
}

func (f *fonteRegimes) abrirProximo() bool {
	if f.atual != nil {
		f.atual.Close()
		f.atual = nil
	}
	if len(f.membros) == 0 {
		return false
	}
	m := f.membros[0]
	f.membros = f.membros[1:]
	r, err := m.Open()
	if err != nil {
		f.err = fmt.Errorf("%s: %w", m.Name, err)
		return false
	}
	f.atual = r
	f.r = bufio.NewReaderSize(&semNUL{r: r, n: &f.est.NULs}, 1<<16)
	cabecalho, err := f.r.ReadString('\n')
	if err != nil && err != io.EOF {
		f.err = fmt.Errorf("%s: %w", m.Name, err)
		return false
	}
	if f.cab, err = lerCabecalhoRegimes(cabecalho); err != nil {
		f.err = fmt.Errorf("%s: %w", m.Name, err)
		return false
	}
	return true
}

func (f *fonteRegimes) Next() bool {
	for {
		if f.err != nil {
			return false
		}
		if f.r == nil && !f.abrirProximo() {
			return false
		}
		linha, err := f.r.ReadString('\n')
		if err != nil && err != io.EOF {
			f.err = err
			return false
		}
		if err == io.EOF {
			f.r = nil // próximo membro na volta seguinte
			if linha == "" {
				continue
			}
		}
		linha = strings.TrimRight(linha, "\r\n")
		if strings.TrimSpace(linha) == "" {
			continue
		}
		f.est.Lidas++
		if f.est.Lidas&0x3fff == 0 {
			if err := f.ctx.Err(); err != nil {
				f.err = err
				return false
			}
		}
		b, ano, regime, motivo := f.cab.linha(linha, f.doArquivo)
		if b == "" {
			if motivo != "" {
				f.est.Rejeitadas++
				if f.est.Rejeitadas > f.est.Lidas/limiteRejeitosPGFN+20 {
					f.err = fmt.Errorf("%s: linhas demais fora do padrão (%d de %d; a última: %s)", f.arq, f.est.Rejeitadas, f.est.Lidas, motivo)
					return false
				}
			}
			continue
		}
		f.valores = append(f.valores[:0], f.arq, b, strconv.Itoa(ano), strconv.Itoa(int(regime)))
		f.est.Gravadas++
		return true
	}
}

func (f *fonteRegimes) Values() ([]any, error) { return f.valores, nil }
func (f *fonteRegimes) Err() error             { return f.err }

// CarregarZipRegimes lê em fluxo todos os CSVs de um zip dos regimes
// tributários e os envia por COPY à tabela de carga "regimes" do esquema,
// marcando as linhas com o nome do zip (sem .zip).
func CarregarZipRegimes(ctx context.Context, db Executor, esquema, caminho string) (Estatisticas, error) {
	var est Estatisticas
	z, err := zip.OpenReader(caminho)
	if err != nil {
		return est, fmt.Errorf("%s: zip ilegível: %w", caminho, err)
	}
	defer z.Close()
	var membros []*zip.File
	for _, m := range z.File {
		if !m.FileInfo().IsDir() && strings.HasSuffix(strings.ToLower(m.Name), ".csv") {
			membros = append(membros, m)
		}
	}
	if len(membros) == 0 {
		return est, fmt.Errorf("%s: nenhum CSV dentro do zip", caminho)
	}
	sort.Slice(membros, func(i, j int) bool { return membros[i].Name < membros[j].Name })
	nome := caminho
	if i := strings.LastIndexAny(caminho, `/\`); i >= 0 {
		nome = caminho[i+1:]
	}
	arq := strings.TrimSuffix(nome, ".zip")
	if _, err := db.Exec(ctx, fmt.Sprintf(`DELETE FROM %s.regimes WHERE arq = $1`, esquema), arq); err != nil {
		return est, err
	}
	fonte := &fonteRegimes{ctx: ctx, membros: membros, doArquivo: TipoZipRegimes(nome), arq: arq, est: &est}
	defer func() {
		if fonte.atual != nil {
			fonte.atual.Close()
		}
	}()
	if _, err := db.CopyFrom(ctx, pgx.Identifier{esquema, "regimes"}, append([]string{"arq"}, colunasRegimes...), fonte); err != nil {
		est.Gravadas = 0
		if fonte.err != nil {
			err = fonte.err
		}
		return est, fmt.Errorf("%s: %w", nome, err)
	}
	return est, nil
}

// AgregarRegimes monta a tabela de regime por raiz de CNPJ e ano: uma linha
// por ano declarado; no empate do mesmo ano, real, presumido, arbitrado,
// imune/isenta. A construção usa o ano mais recente para o regime da
// empresa e guarda todos no histórico da ficha. (Até a versão anterior a
// tabela tinha só o ano mais recente; a construção aceita as duas formas.)
func AgregarRegimes(ctx context.Context, db Executor, esquemaCarga, tabelaDestino string) error {
	return executar(ctx, db,
		fmt.Sprintf(`DROP TABLE IF EXISTS %s`, tabelaDestino),
		fmt.Sprintf(`CREATE TABLE %s AS
SELECT DISTINCT ON (cnpj_basico, ano::smallint) cnpj_basico, ano::smallint AS ano, regime::smallint AS regime
FROM %s.regimes
ORDER BY cnpj_basico, ano::smallint DESC, regime::smallint`, tabelaDestino, esquemaCarga),
		fmt.Sprintf(`ALTER TABLE %s ADD PRIMARY KEY (cnpj_basico, ano)`, tabelaDestino),
		fmt.Sprintf(`ANALYZE %s`, tabelaDestino))
}

// ArquivosRegimes lista os zips do compartilhamento dos regimes. A
// referência só é completa com os quatro (real, presumido, arbitrado e
// imunes/isentas).
func (c *Cliente) ArquivosRegimes(ctx context.Context, base string) ([]ArquivoRemoto, error) {
	entradas, err := c.propfind(ctx, base)
	if err != nil {
		return nil, err
	}
	porTipo := map[int16]ArquivoRemoto{}
	for _, e := range entradas {
		tipo := TipoZipRegimes(e.nome)
		if e.pasta || tipo == 0 {
			continue
		}
		if _, repetido := porTipo[tipo]; repetido {
			return nil, fmt.Errorf("regimes tributários: mais de um zip de %s", NomesRegime[tipo])
		}
		porTipo[tipo] = ArquivoRemoto{Nome: e.nome, URL: base + url.PathEscape(e.nome), Tamanho: e.tamanho, ETag: e.etag, Modificado: e.mod}
	}
	var arquivos []ArquivoRemoto
	var faltam []string
	for _, t := range []int16{RegimeLucroReal, RegimeLucroPresumido, RegimeLucroArbitrado, RegimeImuneIsenta} {
		a, ok := porTipo[t]
		if !ok {
			faltam = append(faltam, NomesRegime[t])
			continue
		}
		arquivos = append(arquivos, a)
	}
	if len(faltam) > 0 {
		return nil, fmt.Errorf("regimes tributários incompletos: faltam %s", strings.Join(faltam, ", "))
	}
	sort.Slice(arquivos, func(i, j int) bool { return arquivos[i].Nome < arquivos[j].Nome })
	return arquivos, nil
}

// ReferenciaRegimes resume a publicação: data da modificação mais recente e
// o começo do hash da listagem (o compartilhamento não tem pastas por mês).
func ReferenciaRegimes(arquivos []ArquivoRemoto) string {
	var maisNova time.Time
	for _, a := range arquivos {
		if t, err := http.ParseTime(a.Modificado); err == nil && t.After(maisNova) {
			maisNova = t
		}
	}
	h := sha256.Sum256([]byte(Assinatura(arquivos)))
	data := "0000-00-00"
	if !maisNova.IsZero() {
		data = maisNova.UTC().Format("2006-01-02")
	}
	return data + "." + hex.EncodeToString(h[:4])
}

// recente diz se algum arquivo foi modificado há menos de espera (pode
// ainda estar subindo).
func recente(arquivos []ArquivoRemoto, espera time.Duration) bool {
	for _, a := range arquivos {
		if t, err := http.ParseTime(a.Modificado); err == nil && time.Since(t) < espera {
			return true
		}
	}
	return false
}

// descobrirRegimes devolve a referência publicada e os quatro zips; ref vazia
// quando a fonte está desligada ou um arquivo acabou de mudar.
func (e *execucao) descobrirRegimes(ctx context.Context) (string, []ArquivoRemoto, error) {
	base := e.s.enderecoRegimes(ctx)
	if base == "" {
		return "", nil, nil
	}
	arquivos, err := e.s.Cliente.ArquivosRegimes(ctx, base)
	if err != nil {
		return "", nil, fmt.Errorf("listagem dos regimes tributários: %w", err)
	}
	if recente(arquivos, e.s.cfg.EsperaPublicacao) {
		slog.Info("regimes tributários modificados há pouco; ficam para a próxima conferência")
		return "", nil, nil
	}
	return ReferenciaRegimes(arquivos), arquivos, nil
}

// referenciaRegimesCarregada devolve a referência dos regimes em
// regime.regime e se a tabela já guarda todos os anos (historico). Tabela
// gravada pela versão anterior (só o ano mais recente) volta com
// historico=false: a publicação é baixada de novo para formar o histórico.
func (e *execucao) referenciaRegimesCarregada(ctx context.Context) (ref string, historico bool, err error) {
	existe, err := tabelaExiste(ctx, e.pool, EsquemaRegimes, "meta")
	if err != nil || !existe {
		return "", false, err
	}
	err = e.pool.QueryRow(ctx, `SELECT referencia, coalesce((to_jsonb(m)->>'historico')::boolean, false) FROM regime.meta m LIMIT 1`).Scan(&ref, &historico)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return ref, historico, err
}

// carregarRegimes baixa, lê e agrega os regimes tributários e os põe em
// regime.regime. Falha aqui nunca impede a carga do CNPJ: quem chama só
// registra o aviso.
func (e *execucao) carregarRegimes(ctx context.Context, remotos []ArquivoRemoto) error {
	const fonte = FonteRegimes
	ref := e.refRegimes
	arquivos, err := e.registrar(ctx, fonte, ref, remotos)
	if err != nil {
		return err
	}
	if err := CriarTabelasDeCarga(ctx, e.pool, EsquemaCarga); err != nil {
		return err
	}
	var contagens map[string]int64
	if err := e.conferirCarregados(ctx, fonte, ref, arquivos, func(a *arquivo) (int64, error) {
		if contagens == nil {
			c, err := e.contagensPorArquivo(ctx, "regimes", "arq")
			if err != nil {
				return 0, err
			}
			contagens = c
		}
		return contagens[strings.TrimSuffix(a.Nome, ".zip")], nil
	}); err != nil {
		return err
	}
	if err := e.conferirDisco(false); err != nil {
		return err
	}
	if err := e.baixar(ctx, fonte, ref, arquivos, 4, 5); err != nil {
		return err
	}
	e.situacao(ctx, "carregando", "lendo os regimes tributários", 5)
	for _, a := range arquivos {
		if a.estado == "carregado" {
			continue
		}
		est, err := CarregarZipRegimes(ctx, e.pool, EsquemaCarga, e.caminho(fonte, ref, a.Nome))
		if err != nil {
			if ctx.Err() == nil {
				e.marcar(ctx, fonte, ref, a, "erro", a.Tamanho, 0, est.Lidas, err.Error())
			}
			return err
		}
		a.linhas = est.Gravadas
		e.marcar(ctx, fonte, ref, a, "carregado", a.Tamanho, est.Gravadas, est.Lidas, "")
		e.somar("regimes", est)
		slog.Info("arquivo carregado", "arquivo", a.Nome, "lidas", est.Lidas, "gravadas", est.Gravadas, "rejeitadas", est.Rejeitadas)
	}
	e.situacao(ctx, "carregando", "agregando os regimes tributários por raiz de CNPJ", 5)
	if err := executar(ctx, e.conn, `SET work_mem = '96MB'`, `SET maintenance_work_mem = '512MB'`, fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS %s`, EsquemaRegimes)); err != nil {
		return err
	}
	if err := AgregarRegimes(ctx, e.conn, EsquemaCarga, EsquemaRegimes+".regime_nova"); err != nil {
		return err
	}
	if err := executar(ctx, e.conn, `BEGIN`,
		`DROP TABLE IF EXISTS regime.regime`,
		`ALTER TABLE regime.regime_nova RENAME TO regime`,
		`ALTER INDEX IF EXISTS regime.regime_nova_pkey RENAME TO regime_pkey`,
		`CREATE TABLE IF NOT EXISTS regime.meta (referencia text NOT NULL, carregada_em timestamptz NOT NULL DEFAULT now())`,
		// historico: a tabela tem todos os anos (e não só o mais recente)
		`ALTER TABLE regime.meta ADD COLUMN IF NOT EXISTS historico boolean NOT NULL DEFAULT false`,
		`DELETE FROM regime.meta`,
		fmt.Sprintf(`INSERT INTO regime.meta (referencia, historico) VALUES ('%s', true)`, strings.ReplaceAll(ref, "'", "")),
		`COMMIT`, `RESET work_mem`, `RESET maintenance_work_mem`); err != nil {
		_, _ = e.conn.Exec(context.WithoutCancel(ctx), `ROLLBACK`)
		return err
	}
	if _, err := e.pool.Exec(ctx, `TRUNCATE carga.regimes`); err != nil {
		return err
	}
	e.limpar(ctx, fonte, ref)
	return nil
}
