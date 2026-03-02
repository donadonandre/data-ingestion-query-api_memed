# Memed Data Ingestion & Query API 🚀

Fala pessoal! Este projeto é uma solução focada em resolver um problema clássico: mastigar um CSV pesado (mais de 1 milhão de linhas) e servir esses dados de forma ultra rápida via API REST. 

Toda a arquitetura foi pensada usando o princípio **KISS (Keep It Simple, Stupid)**. O objetivo aqui foi extrair a máxima performance usando os recursos nativos das ferramentas, garantindo que a aplicação aguente o tranco rodando liso até em uma VPS mais enxuta, sem gastar dinheiro à toa com infraestrutura superdimensionada.

## 🏗️ Arquitetura e Design

Dividimos o problema em duas partes independentes para não misturar as coisas:

- **Worker (A Ingestão):** Feito em Go 1.23. Em vez de carregar o arquivo inteiro na memória (o que fatalmente daria erro de "Out of Memory" em máquinas menores), ele lê o CSV como um fluxo contínuo e divide o trabalho entre várias goroutines (trabalhadores simultâneos). Ele junta pacotes de dados e manda para o banco usando **Bulk UPSERT** (insere vários de uma vez e só atualiza se já existir). O consumo de memória fica estável do início ao fim.
- **API (A Consulta):** Subimos 3 instâncias levinhas da API balanceadas por um proxy reverso (Caddy). Estamos usando o roteamento nativo do Go, sem frameworks pesados, o que deixa o tempo de resposta minúsculo.
- **Database:** PostgreSQL 15 com os índices criados exatamente nas colunas de busca. A regra de acesso também é dividida: quem escreve não lê, e quem lê não escreve.

## 📦 Como Executar

Zero dor de cabeça para testar:

1.  **Pré-requisitos:** Ter o Docker e o Docker Compose instalados.
2.  **Preparação:** Coloque o seu arquivo `segmentations.csv` dentro da pasta `./data/`. *(Não subi no repositório para não pesar o controle de versão).*
3.  **Subindo o projeto:** Na raiz do projeto, rode no terminal:
    ```bash
    docker compose up --build -d
    ```
4.  **Acessos:**
    - **API:** `http://localhost:8080/users/{user_id}/segmentations`
    - **Documentação interativa (ReDoc):** `http://localhost:8080/docs`
    - **Healthcheck (Saúde do sistema):** `http://localhost:8080/health`

## 🧠 Decisões de Engenharia (Visão Pragmática)

- **Menos Nuvem, Mais Código Otimizado:** O foco foi não jogar o problema para a infraestrutura. O processamento em lotes (batch) garante que o banco de dados não sofra um ataque DDoS da nossa própria aplicação, economizando muito em CPU/RAM.
- **Deduplicação Inteligente (Prevenção de Deadlocks):** O Worker limpa registros duplicados do mesmo usuário na própria memória *antes* de mandar o lote para o banco, e ainda ordena as chaves. Isso evita que o Postgres perca tempo (e trave) tentando resolver colisões de transação na mesma linha.
- **O Truque do JSONB:** O campo genérico `data` é salvo como `JSONB` no Postgres. Na API, usamos `json.RawMessage` no Go. Na prática, a API não gasta CPU decodificando e recodificando esse JSON; ela apenas pega o texto do banco e repassa direto para o cliente. É performance pura e simples.
- **Auditoria Silenciosa:** Implementei uma tabela de `ingestion_errors` (Dead Letter Table). Se alguma linha do CSV vier bizarra ou der erro na gravação, o sistema não para. Ele anota o erro nessa tabela para o time analisar depois e segue o jogo. 
- **Segurança sem complicação:** O Worker usa o usuário `app_writer` (só faz insert/update). A API usa o `app_reader` (só faz select). Se a API ficar exposta de alguma forma, é impossível alguém apagar ou alterar a base de dados.

## 🔮 Próximos Passos (Ideias de Evolução)

Pensando em um cenário onde o volume de dados e requisições multiplicasse por 100x, estas seriam algumas rotas de expansão arquitetural que poderíamos adotar:

* **Arquitetura Orientada a Eventos:** Drop do CSV no Amazon S3 engatilhando notificações (SNS/SQS) para os Workers rodarem sob demanda (Serverless).
* **Troca de Paradigma de Banco:** Migração do PostgreSQL para um banco NoSQL puramente chave-valor (como o DynamoDB), focado em leitura massiva.
* **Replicação de Dados:** Adoção de arquitetura Master/Slave no banco relacional (um nó só recebendo as gravações pesadas e réplicas focadas em distribuir as leituras da API).
* **Camada de Cache:** Introdução do Redis na frente da API para segurar chamadas repetidas ao banco de dados.
* **Mensageria Real-time:** Uso de Kafka Streams para ingestões e atualizações contínuas de segmentação.
* **Comunicação Interna:** Substituição de HTTP por gRPC na comunicação interna entre serviços para diminuir o tamanho dos pacotes na rede.