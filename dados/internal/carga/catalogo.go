package carga

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// A pasta da Receita é publicada no dados.gov.br como recurso do conjunto
// do CNPJ, com o link de compartilhamento do Nextcloud
// (https://arquivos.receitafederal.gov.br/index.php/s/{TOKEN}). A carga usa o
// WebDAV público do mesmo compartilhamento.
var reCompartilhamento = regexp.MustCompile(`^https://arquivos\.receitafederal\.gov\.br/(?:index\.php/s|s|public\.php/dav/files)/([A-Za-z0-9]+)/?`)

type recursoCatalogo struct {
	Titulo string `json:"titulo"`
	Name   string `json:"name"`
	Link   string `json:"link"`
	URL    string `json:"url"`
}

// enderecoCNPJ devolve a pasta WebDAV do CNPJ. Sem DADOS_CNPJ_URL e com a
// chave do dados.gov.br, pergunta ao catálogo; qualquer falha cai no endereço
// configurado (o padrão conferido em 22/11/2026), sem parar a carga.
func (s *Servico) enderecoCNPJ(ctx context.Context) string {
	if s.cfg.CNPJURLFixa || s.cfg.ChaveDadosGovBR == "" || s.cfg.CatalogoCNPJ == "" {
		return s.cfg.CNPJURL
	}
	u, err := PastaCNPJNoCatalogo(ctx, http.DefaultClient, s.cfg.CatalogoCNPJ, s.cfg.ChaveDadosGovBR)
	if err != nil {
		slog.Warn("catálogo do dados.gov.br indisponível; uso o endereço configurado", "erro", err, "endereco", s.cfg.CNPJURL)
		return s.cfg.CNPJURL
	}
	if u != s.cfg.CNPJURL {
		slog.Info("pasta do CNPJ localizada pelo dados.gov.br", "endereco", u)
	}
	return u
}

// PastaCNPJNoCatalogo lê o conjunto de dados no Portal de Dados Abertos e
// devolve a pasta WebDAV do recurso "Inscrições no CNPJ".
func PastaCNPJNoCatalogo(ctx context.Context, hc *http.Client, catalogo, chave string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogo, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("chave-api-dados-abertos", chave)
	resp, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("dados.gov.br respondeu %d", resp.StatusCode)
	}
	var corpo struct {
		Resources []recursoCatalogo `json:"resources"`
		Recursos  []recursoCatalogo `json:"recursos"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&corpo); err != nil {
		return "", fmt.Errorf("resposta do dados.gov.br: %w", err)
	}
	return EscolherPastaCNPJ(append(corpo.Resources, corpo.Recursos...))
}

// EscolherPastaCNPJ prefere o recurso cujo título fala em inscrições
// (o outro compartilhamento da Receita no conjunto é o de regimes tributários).
func EscolherPastaCNPJ(recursos []recursoCatalogo) (string, error) {
	var reserva string
	for _, r := range recursos {
		link := strings.TrimSpace(r.Link)
		if link == "" {
			link = strings.TrimSpace(r.URL)
		}
		m := reCompartilhamento.FindStringSubmatch(link)
		if m == nil {
			continue
		}
		pasta := "https://arquivos.receitafederal.gov.br/public.php/dav/files/" + url.PathEscape(m[1]) + "/"
		titulo := strings.ToLower(r.Titulo + " " + r.Name)
		if strings.Contains(titulo, "inscri") {
			return pasta, nil
		}
		if reserva == "" && !strings.Contains(titulo, "regime") {
			reserva = pasta
		}
	}
	if reserva != "" {
		return reserva, nil
	}
	return "", errors.New("conjunto do CNPJ sem recurso da Receita")
}
