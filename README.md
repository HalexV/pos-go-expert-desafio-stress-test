# Desafio Pós Go Expert Stress Test

## Sumário

- [Versões das ferramentas](#versões-das-ferramentas)
- [Executando o projeto](#executando-o-projeto)
  - [Blastoise CLI](#blastoise-cli)
- [Requisitos](#requisitos)

### Versões das ferramentas

[[Sumário](#sumário)]

- Go: 1.24.3
- Docker version 29.0.3, build 511dad6
- Docker Compose: 2.40.3

### Executando o projeto

#### Blastoise CLI

[[Sumário](#sumário)]

Para usar o Blastoise CLI é necessário realizar o build da imagem.

No diretório raiz do projeto rode o comando em um terminal:

```bash
make build
```

Com o build realizado e a imagem criada, para utilizar o Blastoise CLI rode o comando abaixo no terminal:

```bash
docker run --rm blastoise:0.0 --url=<url> --requests=<numero> --concurrency=<numero>
```

**Apenas o parâmetro --url é obrigatório**.

### Requisitos

[[Sumário](#sumário)]

Execução do Teste:

- [x] Realizar requests HTTP para a URL especificada.
- [x] Distribuir os requests de acordo com o nível de concorrência definido.
- [x] Garantir que o número total de requests seja cumprido.

Geração de Relatório:

- [x] Apresentar um relatório ao final dos testes contendo:
  - [x] Tempo total gasto na execução
  - [x] Quantidade total de requests realizados.
  - [x] Quantidade de requests com status HTTP 200.
  - [x] Distribuição de outros códigos de status HTTP (como 404, 500, etc.).
