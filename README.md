# 🔄 Conversor de Unidades

Um conversor de unidades moderno e interativo construído com **HTMX** e **Go**. Sem JavaScript, apenas HTML hipermídia para uma experiência dinâmica e reativa.

## 🚀 Características

- **Conversão de Comprimento**: metros, quilômetros, pés, milhas
- **Conversão de Peso**: quilogramas, gramas, libras, onças
- **Conversão de Temperatura**: Celsius, Fahrenheit, Kelvin
- **Interface Interativa**: Usando HTMX para atualizações dinâmicas sem JavaScript
- **Design Responsivo**: Interface moderna e amigável
- **Zero JavaScript**: Toda interatividade via HTMX
- **Performance**: Backend leve em Go
- **Docker Ready**: Containerização completa

## 📋 Pré-requisitos

- Go 1.21 ou superior
- Docker (opcional)
- Make (opcional)

## 🛠️ Instalação

### Instalação Local

1. Clone o repositório:
```bash
git clone https://github.com/orides/unit-converter.git
cd unit-converter
```

2. Instale as dependências:
```bash
make install
# ou
go mod download
```

3. Configure as variáveis de ambiente:
```bash
cp .env.example .env
# Edite o .env conforme necessário
```

4. Execute a aplicação:
```bash
make run
# ou
go run main.go
```

5. Acesse no navegador:
```
http://localhost:8080
```

### Instalação com Docker

1. Construa a imagem:
```bash
make docker-build
# ou
docker build -t unit-converter:latest .
```

2. Execute o container:
```bash
make docker-run
# ou
docker run -p 8080:8080 --env-file .env unit-converter:latest
```

## 📦 Estrutura do Projeto

```
unit-converter/
├── .github/
│   └── workflows/
│       └── ci.yml              # Pipeline CI/CD
├── handlers/
│   └── converter.go            # Lógica de conversão
├── templates/
│   └── index.html              # Interface HTMX
├── .env.example                # Exemplo de variáveis de ambiente
├── .gitignore                  # Arquivos ignorados pelo Git
├── Dockerfile                  # Configuração Docker
├── go.mod                      # Dependências Go
├── go.sum                      # Checksums das dependências
├── LICENSE                     # Licença MIT
├── main.go                     # Servidor HTTP Go
├── Makefile                    # Comandos de automação
└── README.md                   # Esta documentação
```

## 🎯 Como Usar

### Interface Web

1. Acesse a aplicação no navegador
2. Selecione o tipo de conversão (Comprimento, Peso ou Temperatura)
3. Digite o valor que deseja converter
4. Selecione a unidade de origem
5. Selecione a unidade de destino
6. Clique em "Converter"
7. Veja o resultado instantaneamente

### Unidades Suportadas

#### Comprimento
- **m**: Metros
- **km**: Quilômetros
- **ft**: Pés
- **mi**: Milhas

#### Peso
- **kg**: Quilogramas
- **g**: Gramas
- **lb**: Libras
- **oz**: Onças

#### Temperatura
- **°C**: Celsius
- **°F**: Fahrenheit
- **K**: Kelvin

## 🔧 Comandos Make

```bash
make help              # Mostra todos os comandos disponíveis
make install           # Instala as dependências
make build             # Compila a aplicação
make run               # Executa a aplicação
make dev               # Executa com hot reload (requer air)
make test              # Executa os testes
make test-coverage     # Executa testes com cobertura
make fmt               # Formata o código
make vet               # Analisa o código
make lint              # Executa o linter
make clean             # Remove arquivos compilados
make docker-build      # Constrói a imagem Docker
make docker-run        # Executa o container Docker
```

## 🧪 Testes

Execute os testes com:

```bash
make test
```

Execute com cobertura:

```bash
make test-coverage
```

## 🐳 Docker

### Construir e Executar

```bash
# Construir imagem
docker build -t unit-converter:latest .

# Executar container
docker run -p 8080:8080 unit-converter:latest
```

### Docker Compose (opcional)

Crie um arquivo `docker-compose.yml`:

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - APP_ENV=production
    restart: unless-stopped
```

Execute:

```bash
docker-compose up -d
```

## 🌐 API Endpoints

### GET /
Retorna a página principal com a interface HTMX

### POST /convert
Realiza a conversão de unidades

**Parâmetros:**
- `type`: Tipo de conversão (length, weight, temperature)
- `value`: Valor numérico a ser convertido
- `from_unit`: Unidade de origem
- `to_unit`: Unidade de destino

**Exemplo de resposta:**
```html
<div class="result success">
    <strong>Resultado:</strong> 100 metros = <span class="highlight">0.1000 quilômetros</span>
</div>
```

## 🔐 Variáveis de Ambiente

```env
PORT=8080                    # Porta do servidor
APP_NAME=Unit Converter      # Nome da aplicação
APP_ENV=development          # Ambiente (development/production)
LOG_LEVEL=info              # Nível de log
```

## 🚀 Deploy

### Deploy em Produção

1. Configure as variáveis de ambiente
2. Construa a aplicação:
```bash
go build -o bin/unit-converter main.go
```

3. Execute:
```bash
./bin/unit-converter
```

### Deploy com Docker

```bash
docker pull yourusername/unit-converter:latest
docker run -d -p 8080:8080 --name unit-converter yourusername/unit-converter:latest
```

## 🤝 Contribuindo

Contribuições são bem-vindas! Por favor:

1. Faça um Fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está licenciado sob a Licença MIT - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 👨‍💻 Autor

**Orides**

- GitHub: [@orides](https://github.com/orides)

## 🙏 Agradecimentos

- [HTMX](https://htmx.org/) - Por trazer hipermídia de volta ao HTML
- [Go](https://golang.org/) - Por ser uma linguagem incrível para backends
- Comunidade Open Source

## 📊 Status do Projeto

![CI](https://github.com/orides/unit-converter/workflows/CI/badge.svg)
![Go Version](https://img.shields.io/badge/Go-1.21-00ADD8?style=flat&logo=go)
![HTMX](https://img.shields.io/badge/HTMX-1.9.10-3D72D7?style=flat&logo=htmx)
![License](https://img.shields.io/badge/license-MIT-green)

## 🎓 Tecnologias

- **Backend**: Go 1.21
- **Frontend**: HTMX 1.9.10
- **Styling**: CSS3 puro
- **Containerização**: Docker
- **CI/CD**: GitHub Actions

## 📞 Suporte

Se você encontrar algum problema ou tiver sugestões, por favor abra uma [issue](https://github.com/orides/unit-converter/issues).

---

⭐ Se este projeto foi útil para você, considere dar uma estrela no GitHub!
