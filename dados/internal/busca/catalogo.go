package busca

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
	"github.com/armando-couto/crm-ia/dados/internal/geo"
	"github.com/armando-couto/crm-ia/dados/internal/texto"
)

// A Receita só publica as subclasses (7 dígitos). Divisões, grupos e classes
// vêm da estrutura da CNAE 2.3 do IBGE (API de dados abertos, baixada em
// 22/11/2026): código, nível e descrição, separados por TAB.
//
//go:embed cnae_hierarquia.tsv
var hierarquiaTSV string

type nivelCnae struct {
	codigo, descricao, busca, nivel string
}

// secaoCnae é uma seção da CNAE 2.3 (IBGE): a letra e a faixa de divisões
// (dois primeiros dígitos) que ela abrange.
type secaoCnae struct {
	letra     string
	de, ate   int
	descricao string
}

// secoesCnae são as 21 seções da CNAE 2.3 (IBGE, mesma fonte da hierarquia).
var secoesCnae = []secaoCnae{
	{"A", 1, 3, "AGRICULTURA, PECUÁRIA, PRODUÇÃO FLORESTAL, PESCA E AQÜICULTURA"},
	{"B", 5, 9, "INDÚSTRIAS EXTRATIVAS"},
	{"C", 10, 33, "INDÚSTRIAS DE TRANSFORMAÇÃO"},
	{"D", 35, 35, "ELETRICIDADE E GÁS"},
	{"E", 36, 39, "ÁGUA, ESGOTO, ATIVIDADES DE GESTÃO DE RESÍDUOS E DESCONTAMINAÇÃO"},
	{"F", 41, 43, "CONSTRUÇÃO"},
	{"G", 45, 47, "COMÉRCIO; REPARAÇÃO DE VEÍCULOS AUTOMOTORES E MOTOCICLETAS"},
	{"H", 49, 53, "TRANSPORTE, ARMAZENAGEM E CORREIO"},
	{"I", 55, 56, "ALOJAMENTO E ALIMENTAÇÃO"},
	{"J", 58, 63, "INFORMAÇÃO E COMUNICAÇÃO"},
	{"K", 64, 66, "ATIVIDADES FINANCEIRAS, DE SEGUROS E SERVIÇOS RELACIONADOS"},
	{"L", 68, 68, "ATIVIDADES IMOBILIÁRIAS"},
	{"M", 69, 75, "ATIVIDADES PROFISSIONAIS, CIENTÍFICAS E TÉCNICAS"},
	{"N", 77, 82, "ATIVIDADES ADMINISTRATIVAS E SERVIÇOS COMPLEMENTARES"},
	{"O", 84, 84, "ADMINISTRAÇÃO PÚBLICA, DEFESA E SEGURIDADE SOCIAL"},
	{"P", 85, 85, "EDUCAÇÃO"},
	{"Q", 86, 88, "SAÚDE HUMANA E SERVIÇOS SOCIAIS"},
	{"R", 90, 93, "ARTES, CULTURA, ESPORTE E RECREAÇÃO"},
	{"S", 94, 96, "OUTRAS ATIVIDADES DE SERVIÇOS"},
	{"T", 97, 97, "SERVIÇOS DOMÉSTICOS"},
	{"U", 99, 99, "ORGANISMOS INTERNACIONAIS E OUTRAS INSTITUIÇÕES EXTRATERRITORIAIS"},
}

// secaoPorLetra devolve a seção pela letra (sem caixa); ok=false fora de A
// a U.
func secaoPorLetra(v string) (secaoCnae, bool) {
	v = strings.ToUpper(strings.TrimSpace(v))
	for _, s := range secoesCnae {
		if s.letra == v {
			return s, true
		}
	}
	return secaoCnae{}, false
}

// letraDaSecao reconhece a consulta por seção: "G", "secao G", "seção g".
func letraDaSecao(q string) (secaoCnae, bool) {
	t := texto.SemAcento(q)
	t = strings.TrimSpace(strings.TrimPrefix(t, "SECAO"))
	if len(t) != 1 {
		return secaoCnae{}, false
	}
	return secaoPorLetra(t)
}

// divisaoNaSecao diz se o código (divisão, grupo, classe ou subclasse)
// pertence à seção.
func divisaoNaSecao(codigo string, s secaoCnae) bool {
	if len(codigo) < 2 {
		return false
	}
	d, err := strconv.Atoi(codigo[:2])
	return err == nil && d >= s.de && d <= s.ate
}

var hierarquia = func() []nivelCnae {
	var itens []nivelCnae
	for _, s := range secoesCnae {
		d := frase(s.descricao)
		itens = append(itens, nivelCnae{codigo: s.letra, nivel: "secao", descricao: d, busca: texto.SemAcento(d)})
	}
	for _, l := range strings.Split(hierarquiaTSV, "\n") {
		c := strings.SplitN(strings.TrimSpace(l), "\t", 3)
		if len(c) != 3 {
			continue
		}
		d := frase(c[2])
		itens = append(itens, nivelCnae{codigo: c[0], nivel: c[1], descricao: d, busca: texto.SemAcento(d)})
	}
	return itens
}()

// frase põe em caixa de frase a descrição que o IBGE publica em maiúsculas,
// para ficar igual às subclasses da Receita.
func frase(s string) string {
	r := []rune(strings.ToLower(s))
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

var nomesUF = map[string]string{
	"AC": "Acre", "AL": "Alagoas", "AM": "Amazonas", "AP": "Amapá", "BA": "Bahia", "CE": "Ceará", "DF": "Distrito Federal",
	"ES": "Espírito Santo", "GO": "Goiás", "MA": "Maranhão", "MG": "Minas Gerais", "MS": "Mato Grosso do Sul", "MT": "Mato Grosso",
	"PA": "Pará", "PB": "Paraíba", "PE": "Pernambuco", "PI": "Piauí", "PR": "Paraná", "RJ": "Rio de Janeiro", "RN": "Rio Grande do Norte",
	"RO": "Rondônia", "RR": "Roraima", "RS": "Rio Grande do Sul", "SC": "Santa Catarina", "SE": "Sergipe", "SP": "São Paulo",
	"TO": "Tocantins", "EX": "Exterior",
}

type faixa struct{ min, max int32 }

type municipio struct {
	ItemMunicipio
	busca string
}

// catalogo é a parte pequena da base mantida em memória por versão:
// catálogos e faixas de id.
type catalogo struct {
	base Base
	// estrutura do esquema (carga.Estrutura*); abaixo de EstruturaFiltros os
	// filtros e as ordens novos ficam indisponíveis até a reconstrução, e
	// abaixo de EstruturaFicha os campos novos da ficha saem nulos ou vazios
	estrutura int
	// trimestres da PGFN guardados no histórico da dívida, do mais antigo ao
	// mais recente
	trimestres []string
	// dividaTotal da meta; nil em esquema anterior à EstruturaFicha (a soma
	// é feita uma vez, na primeira consulta das estatísticas)
	dividaTotal *float64
	muDivida    sync.Mutex
	cnaes       []nivelCnae // subclasses da Receita seguidas da hierarquia do IBGE
	cnaeDesc    map[int]string
	subclasses  []int // códigos de 7 dígitos, para expandir prefixos
	municipios  []municipio
	munPorCod   map[int]*municipio
	naturezas   []ItemNatureza
	natDesc     map[int]string
	ufs         []ItemUF
	faixaUF     map[string]faixa
	faixaMun    map[int]faixa
}

// Servico consulta um esquema de serviço (prospec ou prospec_amostra).
type Servico struct {
	pool    *pgxpool.Pool
	esquema string
	amostra bool

	mu  sync.Mutex
	cat *catalogo
}

// Novo cria o serviço de busca sobre o esquema.
func Novo(pool *pgxpool.Pool, esquema string, amostra bool) *Servico {
	return &Servico{pool: pool, esquema: esquema, amostra: amostra}
}

func semBase(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && (pg.Code == "42P01" || pg.Code == "3F000")
}

func estourouTempo(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "57014"
}

// versao lê a versão do esquema em uso.
func (s *Servico) versao(ctx context.Context) (string, error) {
	var v string
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`SELECT versao FROM %s.meta LIMIT 1`, s.esquema)).Scan(&v)
	if semBase(err) || errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoPronta
	}
	return v, err
}

// catalogoAtual devolve os catálogos da versão em uso, recarregando quando a
// base foi trocada.
func (s *Servico) catalogoAtual(ctx context.Context) (*catalogo, error) {
	v, err := s.versao(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cat != nil && s.cat.base.Versao == v {
		return s.cat, nil
	}
	c, err := s.carregarCatalogo(ctx)
	if err != nil {
		if semBase(err) {
			return nil, ErrNaoPronta
		}
		return nil, err
	}
	s.cat = c
	return c, nil
}

func (s *Servico) carregarCatalogo(ctx context.Context) (*catalogo, error) {
	e := s.esquema
	c := &catalogo{cnaeDesc: map[int]string{}, munPorCod: map[int]*municipio{}, natDesc: map[int]string{}, faixaUF: map[string]faixa{}, faixaMun: map[int]faixa{}}
	var atualizada time.Time
	// referencia_regimes e estrutura não existem na meta de esquemas antigos
	if err := s.pool.QueryRow(ctx, fmt.Sprintf(`SELECT versao, referencia_cnpj, referencia_pgfn, empresas, socios, devedores, atualizada_em, amostra, ufs,
       coalesce(to_jsonb(m)->>'referencia_regimes', ''), coalesce((to_jsonb(m)->>'estrutura')::int, 1),
       (to_jsonb(m)->>'divida_total')::float8
FROM %s.meta m LIMIT 1`, e)).
		Scan(&c.base.Versao, &c.base.ReferenciaCNPJ, &c.base.ReferenciaPGFN, &c.base.Empresas, &c.base.Socios, &c.base.Devedores, &atualizada, &c.base.Amostra, &c.base.UFs,
			&c.base.ReferenciaRegimes, &c.estrutura, &c.dividaTotal); err != nil {
		return nil, err
	}
	if c.estrutura >= carga.EstruturaFicha {
		linhas, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT referencia FROM %s.divida_trimestre ORDER BY referencia`, e))
		if err != nil {
			return nil, err
		}
		if c.trimestres, err = pgx.CollectRows(linhas, pgx.RowTo[string]); err != nil {
			return nil, err
		}
	}
	c.base.Pronta, c.base.AtualizadaEm = true, &atualizada
	if c.base.UFs == nil {
		c.base.UFs = []string{}
	}

	linhas, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT codigo, descricao, descricao_busca FROM %s.cnae ORDER BY codigo`, e))
	if err != nil {
		return nil, err
	}
	var cod int
	var desc, busca string
	if _, err := pgx.ForEachRow(linhas, []any{&cod, &desc, &busca}, func() error {
		c.cnaes = append(c.cnaes, nivelCnae{codigo: fmt.Sprintf("%07d", cod), descricao: desc, busca: busca, nivel: "subclasse"})
		c.cnaeDesc[cod] = desc
		c.subclasses = append(c.subclasses, cod)
		return nil
	}); err != nil {
		return nil, err
	}
	c.cnaes = append(c.cnaes, hierarquia...)

	linhas, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT codigo, descricao FROM %s.natureza ORDER BY codigo`, e))
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(linhas, []any{&cod, &desc}, func() error {
		c.naturezas = append(c.naturezas, ItemNatureza{Codigo: cod, Descricao: desc, PessoaFisica: cod == 2135 || (cod >= 4000 && cod <= 4999)})
		c.natDesc[cod] = desc
		return nil
	}); err != nil {
		return nil, err
	}

	linhas, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT codigo, nome, nome_busca, uf, empresas FROM %s.municipio ORDER BY empresas DESC, nome`, e))
	if err != nil {
		return nil, err
	}
	var m municipio
	if _, err := pgx.ForEachRow(linhas, []any{&m.Codigo, &m.Nome, &m.busca, &m.UF, &m.Empresas}, func() error {
		c.municipios = append(c.municipios, m)
		return nil
	}); err != nil {
		return nil, err
	}
	for i := range c.municipios {
		m := &c.municipios[i]
		c.munPorCod[m.Codigo] = m
		// população e coordenadas vêm da referência embutida (internal/geo)
		if g, ok := geo.Buscar(m.Codigo); ok {
			if g.TemPop {
				h := g.Habitantes
				m.Habitantes = &h
			}
			if g.TemCoord {
				lat, lon := g.Lat, g.Lon
				m.Lat, m.Lon = &lat, &lon
			}
		}
	}

	linhas, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT uf, id_min, id_max, n FROM %s.faixa_uf ORDER BY uf`, e))
	if err != nil {
		return nil, err
	}
	var uf string
	var f faixa
	var n int
	if _, err := pgx.ForEachRow(linhas, []any{&uf, &f.min, &f.max, &n}, func() error {
		c.faixaUF[uf] = f
		nome := nomesUF[uf]
		if nome == "" {
			nome = uf
		}
		c.ufs = append(c.ufs, ItemUF{UF: uf, Nome: nome, Empresas: n})
		return nil
	}); err != nil {
		return nil, err
	}

	linhas, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT municipio, min(id_min), max(id_max) FROM %s.faixa_mun WHERE municipio IS NOT NULL GROUP BY municipio`, e))
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(linhas, []any{&cod, &f.min, &f.max}, func() error {
		c.faixaMun[cod] = f
		return nil
	}); err != nil {
		return nil, err
	}
	return c, nil
}

// Situacao devolve o resumo da base em uso; base que ainda não existe volta
// com pronta = false e sem erro.
func (s *Servico) Situacao(ctx context.Context) (Base, error) {
	c, err := s.catalogoAtual(ctx)
	if errors.Is(err, ErrNaoPronta) {
		return Base{Amostra: s.amostra, UFs: []string{}}, nil
	}
	if err != nil {
		return Base{}, err
	}
	b := c.base
	b.Amostra = s.amostra || b.Amostra
	// espaço do esquema de serviço, das tabelas de carga e da dívida ativa
	_ = s.pool.QueryRow(ctx, `SELECT coalesce(sum(pg_total_relation_size(c.oid)), 0)::bigint FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = ANY($1) AND c.relkind = 'r'`, []string{s.esquema, "carga", "pgfn"}).Scan(&b.EspacoBytes)
	return b, nil
}

func limite(pedido, padrao, maximo int) int {
	if pedido <= 0 {
		return padrao
	}
	return min(pedido, maximo)
}

func listaDeCodigos(v string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Split(v, ",") {
		if d := texto.SoDigitos(p); d != "" && len(m) < 200 {
			m[d] = true
		} else if s, ok := secaoPorLetra(p); ok && len(m) < 200 {
			m[s.letra] = true // seção (letra)
		}
	}
	return m
}

func itemCnae(n nivelCnae) ItemCnae {
	return ItemCnae{Codigo: n.codigo, Descricao: n.descricao, Nivel: n.nivel, Prefixo: n.codigo}
}

// CatalogoCnaes busca por texto sem acento ou por prefixo de código, em
// qualquer nível (seção, divisão, grupo, classe, subclasse). A letra de uma
// seção ("G", "seção G") devolve a seção e as divisões dela. codigos casa
// código exato em qualquer nível, inclusive a letra da seção (para rotular
// um segmento salvo).
func (s *Servico) CatalogoCnaes(ctx context.Context, q, nivel, codigos string, lim int) ([]ItemCnae, error) {
	c, err := s.catalogoAtual(ctx)
	if err != nil {
		return nil, err
	}
	itens := []ItemCnae{}
	if strings.TrimSpace(codigos) != "" {
		quais := listaDeCodigos(codigos)
		for _, n := range c.cnaes {
			if quais[n.codigo] && (nivel == "" || nivel == n.nivel) {
				itens = append(itens, itemCnae(n))
			}
		}
		return itens, nil
	}
	lim = limite(lim, 20, 50)
	termo := texto.SemAcento(q)
	prefixo := ""
	if d := texto.SoDigitos(q); d != "" && strings.Trim(q, "0123456789.-/ ") == "" {
		prefixo, termo = d, ""
	}
	secao, porSecao := letraDaSecao(q)
	ordem := map[string]int{"secao": 0, "divisao": 1, "grupo": 2, "classe": 3, "subclasse": 4}
	var achados []nivelCnae
	for _, n := range c.cnaes {
		if nivel != "" && nivel != n.nivel {
			continue
		}
		if porSecao {
			// a seção e as divisões dela
			if (n.nivel == "secao" && n.codigo == secao.letra) || (n.nivel == "divisao" && divisaoNaSecao(n.codigo, secao)) {
				achados = append(achados, n)
			}
			continue
		}
		if prefixo != "" && !strings.HasPrefix(n.codigo, prefixo) {
			continue
		}
		if termo != "" && !strings.Contains(n.busca, termo) {
			continue
		}
		achados = append(achados, n)
	}
	// do mais geral para o mais específico; dentro do nível, por código
	sort.SliceStable(achados, func(i, j int) bool {
		if ordem[achados[i].nivel] != ordem[achados[j].nivel] {
			return ordem[achados[i].nivel] < ordem[achados[j].nivel]
		}
		return achados[i].codigo < achados[j].codigo
	})
	for _, n := range achados[:min(len(achados), lim)] {
		itens = append(itens, itemCnae(n))
	}
	return itens, nil
}

// CatalogoMunicipios lista municípios com empresas ativas, do maior para o
// menor.
func (s *Servico) CatalogoMunicipios(ctx context.Context, uf, q, codigos string, lim int) ([]ItemMunicipio, error) {
	c, err := s.catalogoAtual(ctx)
	if err != nil {
		return nil, err
	}
	itens := []ItemMunicipio{}
	if strings.TrimSpace(codigos) != "" {
		for cod := range listaDeCodigos(codigos) {
			n, _ := strconv.Atoi(cod)
			if m := c.munPorCod[n]; m != nil {
				itens = append(itens, m.ItemMunicipio)
			}
		}
		sort.Slice(itens, func(i, j int) bool { return itens[i].Empresas > itens[j].Empresas })
		return itens, nil
	}
	lim = limite(lim, 20, 50)
	uf = strings.ToUpper(strings.TrimSpace(uf))
	termo := texto.SemAcento(q)
	for _, m := range c.municipios {
		if uf != "" && m.UF != uf {
			continue
		}
		if termo != "" && !strings.Contains(m.busca, termo) {
			continue
		}
		itens = append(itens, m.ItemMunicipio)
		if len(itens) == lim {
			break
		}
	}
	return itens, nil
}

// MunicipioProximo devolve o município cuja sede fica mais perto do ponto
// (botão "usar meu local"). Não depende da base carregada: a referência dos
// municípios é embutida.
func (s *Servico) MunicipioProximo(_ context.Context, lat, lon float64) (MunicipioProximo, error) {
	if math.IsNaN(lat) || math.IsNaN(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return MunicipioProximo{}, invalido("lat e lon devem ser coordenadas válidas (graus decimais)")
	}
	m, d, ok := geo.Proximo(lat, lon)
	if !ok {
		return MunicipioProximo{}, ErrNaoEncontrado
	}
	return MunicipioProximo{Codigo: m.Codigo, Nome: m.Nome, UF: m.UF, DistanciaKm: math.Round(d*10) / 10}, nil
}

// CatalogoNaturezas lista as naturezas jurídicas.
func (s *Servico) CatalogoNaturezas(ctx context.Context) ([]ItemNatureza, error) {
	c, err := s.catalogoAtual(ctx)
	if err != nil {
		return nil, err
	}
	return append([]ItemNatureza{}, c.naturezas...), nil
}

// CatalogoUFs lista as UFs com empresas ativas na base.
func (s *Servico) CatalogoUFs(ctx context.Context) ([]ItemUF, error) {
	c, err := s.catalogoAtual(ctx)
	if err != nil {
		return nil, err
	}
	return append([]ItemUF{}, c.ufs...), nil
}
