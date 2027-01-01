package restclient

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

type TransferenciaSolicitacaoReq struct {
	ContaOrigem  int     `json:"contaOrigem"`
	ContaDestino int     `json:"contaDestino"`
	Valor        float64 `json:"valor"`
}

type TransferenciaSolicitacaoResp struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type TransferenciaConsultaResp struct {
	ID     string `json:"id"`
	Status int    `json:"status"`
}

// consultarTransferencia consulta o status de uma transferência uma vez.
// Retorna concluido=true quando o loop de polling deve parar (sucesso,
// erro de consulta fatal ou status de erro), junto com o erro correspondente.
func consultarTransferencia(ctx context.Context, logger *slog.Logger, api API, id string, timeoutErr func() error) (concluido bool, err error) {
	logger.Info("consultando transferência", "id", id)

	var consultaResp TransferenciaConsultaResp

	err = api.doJSON(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/transferencia/status/%s", url.PathEscape(id)),
		nil,
		&consultaResp,
	)
	if err != nil {
		if ctx.Err() != nil {
			return true, timeoutErr()
		}

		logger.Error("erro ao consultar transferência", "id", id, "erro", err)
		return false, nil
	}

	if consultaResp.Status == 1 {
		logger.Info("transferência concluída com sucesso", "id", id)
		return true, nil
	}

	if consultaResp.Status > 1 {
		return true, fmt.Errorf("transferência %s concluída com erro. Status: %d", id, consultaResp.Status)
	}

	logger.Info("transferência ainda não concluída", "id", id, "status", consultaResp.Status)
	return false, nil
}

func ExecutarTransferencia(logger *slog.Logger) error {

	req := TransferenciaSolicitacaoReq{
		ContaOrigem:  1,
		ContaDestino: 2,
		Valor:        0.01,
	}

	resp := TransferenciaSolicitacaoResp{}

	api := API{
		baseURL: "http://localhost:8081/api/",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	err := api.doJSON(
		ctx,
		http.MethodPost,
		"/transferencia",
		req,
		&resp,
	)

	if err != nil {
		logger.Error("erro ao solicitar transferência", "req", req, "erro", err)
		return err
	}

	logger.Info("solicitação efetuada com sucesso", "resp", resp)
	ctx, cancel = context.WithTimeout(
		context.Background(),
		8*time.Second,
	)
	defer cancel()

	timeoutErr := func() error {
		return fmt.Errorf("Tempo limite atingido ao consultar transferência %s: %w", resp.ID, ctx.Err())
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			concluido, err := consultarTransferencia(ctx, logger, api, resp.ID, timeoutErr)
			if concluido {
				return err
			}

		case <-ctx.Done():
			return timeoutErr()
		}
	}
}
