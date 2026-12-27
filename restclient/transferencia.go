package restclient

import (
	"context"
	"fmt"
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

func ExecutarTransferencia() error {

	req := TransferenciaSolicitacaoReq{
		ContaOrigem:  2,
		ContaDestino: 1,
		Valor:        1.00,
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
		fmt.Printf("Erro ao solicitar transferência %+v: %v\n", req, err)
		return err
	}

	fmt.Printf("Solicitação efetuada com sucesso: %+v\n", resp)

	type TransferenciaConsultaResp struct {
		ID     string `json:"id"`
		Status int    `json:"status"`
	}

	ctx, cancel = context.WithTimeout(
		context.Background(),
		8*time.Second,
	)
	defer cancel()

	timeoutErr := func() error {
		fmt.Println("Tempo limite atingido para consulta da transferência.")
		return fmt.Errorf("consultar transferência %s: %w", resp.ID, ctx.Err())
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Printf("Consultando transferência %s...\n", resp.ID)

			var consultaResp TransferenciaConsultaResp
			err := api.doJSON(
				ctx,
				http.MethodGet,
				fmt.Sprintf("/transferencia/status/%s", url.PathEscape(resp.ID)),
				nil,
				&consultaResp,
			)
			if err != nil {
				if ctx.Err() != nil {
					return timeoutErr()
				}

				fmt.Printf("Erro ao consultar transferência %s: %v\n", resp.ID, err)
				continue
			}

			if consultaResp.Status == 1 {
				fmt.Printf("Transferência %s concluída com sucesso!\n", resp.ID)
				return nil
			}

			if consultaResp.Status > 1 {
				return fmt.Errorf("transferência %s concluída com erro. Status: %d", resp.ID, consultaResp.Status)
			}

			fmt.Printf("Transferência %s ainda não concluída. Status: %d\n", resp.ID, consultaResp.Status)

		case <-ctx.Done():
			return timeoutErr()
		}
	}
}
