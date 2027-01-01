package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/marcosramiro/testego/fundamentos"
	"github.com/marcosramiro/testego/restclient"
)

const (
	green = "\033[32m"
	reset = "\033[0m"
)

var bannerLines = []string{
	`    _                             _                _          ____       `,
	`   / \   _ __  _ __ ___ _ __   __| | ___ _ __   __| | ___    / ___| ___  `,
	`  / _ \ | '_ \| '__/ _ \ '_ \ / _` + "`" + ` |/ _ \ '_ \ / _` + "`" + ` |/ _ \  | |  _ / _ \ `,
	` / ___ \| |_) | | |  __/ | | | (_| |  __/ | | | (_| | (_) | | |_| | (_) |`,
	`/_/   \_\ .__/|_|  \___|_| |_|\__,_|\___|_| |_|\__,_|\___/   \____|\___/ `,
	`        |_|                                                              `,
}

func printBanner(version string) {
	fmt.Print(green)
	fmt.Println(strings.Join(bannerLines, "\n"))
	fmt.Print(reset)

	// Linha de rodapé no estilo Spring Boot
	fmt.Printf(" :: Aprendendo Go ::%s(%s)\n\n", strings.Repeat(" ", 40), version)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	printBanner("v1.0.0")

	// fundamentos.Principal()

	if err := restclient.ExecutarTransferencia(logger); err != nil {
		logger.Error("Erro ao executar transferência", "erro", err)
	}

	f := fundamentos.NewExemploDB(logger)
	if err := f.Run(); err != nil {
		logger.Error("Erro ao executar exemplo de banco de dados", "erro", err)
	}

	// ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// defer cancel()

	// secret, err := buscarSecret(ctx, "secret/minha_senha", "secret/minha_senha")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("Secret carregado com sucesso (%d caracteres) %s \n", len(secret), secret)

	/*	if err := fundamentos.RunGoroutines(); err != nil {
			log.Fatal(err)
		}
	*/
}

func buscarSecret(ctx context.Context, secretName, chave string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("sa-east-1"))
	if err != nil {
		return "", fmt.Errorf("erro ao carregar configuração da AWS: %w", err)
	}

	client := secretsmanager.NewFromConfig(cfg)
	result, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	})
	if err != nil {
		return "", fmt.Errorf("erro ao buscar secret %q: %w", secretName, err)
	}

	if result.SecretString == nil {
		return "", fmt.Errorf("secret %q sem SecretString (pode estar em SecretBinary)", secretName)
	}

	var dados map[string]string
	if err := json.Unmarshal([]byte(*result.SecretString), &dados); err != nil {
		return "", fmt.Errorf("erro ao converter JSON do secret %q: %w", secretName, err)
	}

	valor, ok := dados[chave]
	if !ok {
		return "", fmt.Errorf("chave %q não encontrada no secret %q", chave, secretName)
	}

	return valor, nil
}
