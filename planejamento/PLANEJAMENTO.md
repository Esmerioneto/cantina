# Planejamento do Sistema de Vendas da Cantina

> **Status:** planejamento inicial --- requisitos funcionais levantados;
> algumas decisões técnicas ainda precisam ser confirmadas.\
> **Plataforma-alvo:** tablet Android.\
> **Linguagem:** Go (Golang).\
> **Banco de dados:** SQLite.\
> **Prioridades:** simplicidade, baixo consumo de recursos, rapidez e
> operação offline.

## 1. Objetivo

Desenvolver um sistema leve de vendas para uma cantina de igreja, com
experiência semelhante à de uma lanchonete. O sistema deverá permitir
cadastrar produtos, realizar pedidos, controlar estoque, registrar
pagamentos e acompanhar valores pendentes.

A aplicação deverá ser adequada ao uso por toque em tablet Android e
funcionar localmente, sem depender de conexão com a internet para as
operações essenciais.

## 2. Arquitetura e execução

-   Um único executável compilado em Go.
-   O modo administrativo será iniciado com um parâmetro, inicialmente
    previsto como `sistema admin`.
-   O frontend de vendas será iniciado sem parâmetro, inicialmente
    previsto como `sistema`.
-   Ambos os modos utilizarão a mesma camada de regras de negócio e o
    mesmo banco SQLite.
-   A interface deverá ser responsiva e otimizada para tablet,
    preferencialmente em orientação horizontal.

**Decisão técnica pendente:** definir como o executável Go será iniciado
no Android: 1. Aplicação Android/APK que incorpora ou inicia o serviço
Go; 2. Serviço HTTP local Go acessado pelo navegador do tablet; 3.
Execução por ambiente como Termux.

A escolha afeta empacotamento, inicialização automática, permissões para
fotos e distribuição. Não assumir uma dessas opções sem validação.

## 3. Perfis e módulos

### 3.1 Frontend de vendas

-   Exibir catálogo de produtos com fotografia, nome, descrição e preço.
-   Organizar produtos por categorias.
-   Permitir adicionar produtos ao pedido e alterar quantidades.
-   Exibir carrinho, subtotais e total atualizado.
-   Permitir remover itens antes da confirmação.
-   Finalizar pedido escolhendo a forma de pagamento: dinheiro, PIX ou
    depois.

### 3.2 Administração

-   Cadastro, edição e desativação de produtos.
-   Cadastro e manutenção de categorias.
-   Cadastro da foto do produto.
-   Definição de nome, descrição, preço e quantidade em estoque.
-   Ajustes manuais de estoque com motivo e histórico.
-   Consulta de pedidos e vendas.
-   Consulta e baixa de pagamentos pendentes.
-   Cancelamento de itens de pedidos finalizados.
-   Relatórios de vendas, pagamentos e movimentações de estoque.

## 4. Cadastro de produtos

Cada produto deverá conter, no mínimo:

-   Identificador único;
-   Nome;
-   Descrição;
-   Foto/imagem;
-   Preço de venda;
-   Quantidade disponível em estoque;
-   Categoria;
-   Situação (ativo/inativo);
-   Data de criação e última atualização.

Produtos inativos não devem aparecer no catálogo de novas vendas, mas
devem permanecer disponíveis no histórico dos pedidos.

As imagens devem ser armazenadas localmente no dispositivo, em diretório
gerenciado pela aplicação; o SQLite armazenará o caminho ou
identificador do arquivo, evitando guardar imagens grandes diretamente
no banco, salvo justificativa técnica.

## 5. Fluxo de venda

1.  Operador visualiza o catálogo.
2.  Seleciona produtos e quantidades.
3.  O sistema apresenta o carrinho e o total.
4.  Operador seleciona a forma de pagamento.
5.  O sistema valida disponibilidade de estoque.
6.  O pedido é gravado e o estoque é baixado em uma transação atômica.
7.  O pedido passa a integrar o histórico de vendas.

Não permitir quantidade superior ao estoque disponível, conforme regra
inicial. A validação deverá ocorrer novamente no momento de confirmar o
pedido, não apenas ao adicionar o produto ao carrinho.

## 6. Formas de pagamento

### 6.1 Dinheiro

Registrar a venda como paga, com forma de pagamento `DINHEIRO`.

### 6.2 PIX

Registrar a venda como paga, com forma de pagamento `PIX`. Nesta
primeira versão, o registro é manual; não presumir integração ou
confirmação automática junto a instituições financeiras.

### 6.3 Depois --- pagamento pendente

Ao selecionar `DEPOIS`:

-   Exigir o nome da pessoa antes de concluir o pedido;
-   Registrar o pedido e seus itens;
-   Registrar o nome informado associado ao pedido;
-   Marcar o pagamento como `PENDENTE`;
-   Baixar o estoque normalmente;
-   Incluir o valor no total em aberto da pessoa.

Uma pessoa poderá possuir vários pedidos pendentes. Cada pedido deverá
permanecer individualizado, com data, itens, quantidades e valor
próprios.

### 6.4 Baixa posterior pelo administrador

Na área administrativa, permitir:

-   Listar pedidos pendentes;
-   Pesquisar pelo nome da pessoa;
-   Consultar os pedidos e o saldo pendente por pessoa;
-   Abrir os detalhes de cada pedido;
-   Registrar o recebimento;
-   Informar a forma de pagamento efetivamente recebida (dinheiro ou
    PIX);
-   Registrar data/hora e administrador responsável pela baixa.

Ao receber o pagamento, atualizar a situação financeira do pedido para
`PAGO`, preservando o histórico. A baixa financeira não deve movimentar
o estoque novamente.

**Escopo inicial:** o pagamento posterior quita o pedido integralmente.
Pagamentos parciais, divisão entre formas de pagamento e cadastro formal
de clientes ficam como possíveis evoluções, salvo decisão posterior.

## 7. Estoque e movimentações

Toda alteração de estoque deverá gerar uma movimentação rastreável,
contendo:

-   Produto;
-   Quantidade movimentada;
-   Tipo (entrada, saída de venda, ajuste ou devolução por
    cancelamento);
-   Data/hora;
-   Origem da movimentação (pedido, cancelamento ou ajuste);
-   Responsável, quando aplicável;
-   Motivo ou observação.

A finalização do pedido e a baixa do estoque deverão ocorrer na mesma
transação SQLite. Se qualquer etapa falhar, toda a operação deverá ser
revertida.

## 8. Cancelamento de itens após a finalização

O administrador poderá cancelar um item, ou parte da quantidade de um
item, mesmo depois de o pedido ter sido finalizado.

O cancelamento deverá:

-   Preservar o registro original do item;
-   Registrar quantidade cancelada, valor unitário original e valor do
    cancelamento;
-   Exigir motivo;
-   Registrar data/hora e administrador responsável;
-   Atualizar o total válido do pedido e, quando aplicável, o saldo
    pendente;
-   Impedir que a mesma quantidade seja cancelada duas vezes;
-   Manter o histórico do valor original e dos ajustes.

### 8.1 Decisão de devolução ao estoque

Em cada cancelamento, o administrador deverá escolher explicitamente:

-   **Devolver ao estoque:** gerar uma movimentação de entrada vinculada
    ao cancelamento;
-   **Não devolver ao estoque:** manter a baixa original, sem entrada de
    estoque.

A decisão e seu responsável deverão ficar registrados. A movimentação de
devolução, quando escolhida, deve ser única e idempotente.

### 8.2 Efeito financeiro

-   Pedido ainda pendente: reduzir o valor em aberto pelo valor
    cancelado.
-   Pedido já pago: registrar um ajuste financeiro/crédito relacionado
    ao cancelamento; não apagar nem reescrever o recebimento original.

A política operacional para devolver esse crédito (por exemplo,
dinheiro, PIX ou crédito para a pessoa) deverá ser definida antes de
implementar o fluxo de reembolso.

## 9. Histórico e relatórios

Manter histórico consultável de:

-   Pedidos e respectivos itens;
-   Forma e situação do pagamento;
-   Valores originais e valores ajustados;
-   Cancelamentos e motivos;
-   Baixas de pagamentos pendentes;
-   Movimentações de estoque;
-   Ajustes manuais.

Relatórios previstos:

-   Vendas por período;
-   Vendas por produto;
-   Quantidades vendidas por produto;
-   Total recebido por forma de pagamento;
-   Pedidos e valores pendentes;
-   Valores recebidos posteriormente;
-   Cancelamentos;
-   Posição atual e movimentação de estoque.

Os relatórios deverão distinguir valor bruto original,
cancelamentos/ajustes, valor líquido e valores efetivamente recebidos.

## 10. Referência visual do frontend

A imagem `referencia-visual-frontend-cantina.png`, incluída junto deste
documento, é a referência visual a ser fornecida à IA e à equipe de
implementação.

Diretrizes visuais:

-   Tema escuro moderno, com fundo grafite e detalhes em azul;
-   Menu lateral com categorias e ícones;
-   Catálogo em grade com fotografias dos produtos;
-   Nome e preço fáceis de localizar;
-   Carrinho de pedidos persistente à direita;
-   Controles de quantidade grandes e adequados ao toque;
-   Total da venda em destaque;
-   Ações de pagamento com cores distintas;
-   Botão de finalização destacado;
-   Layout adaptado à tela de tablet, priorizando orientação horizontal.

A referência define direção estética e organização geral, não deve ser
copiada de forma rígida. Todos os produtos, preços, categorias e itens
do carrinho devem ser dados dinâmicos vindos da aplicação.

## 11. Requisitos não funcionais

-   Operação offline para cadastro, vendas, estoque e consultas locais;
-   Inicialização rápida e baixo consumo de memória;
-   Interface responsiva e confortável para toque;
-   Persistência confiável em SQLite;
-   Uso de transações para operações financeiras e de estoque;
-   Tratamento de erros sem perda silenciosa de dados;
-   Backup e restauração do banco e das imagens;
-   Logs locais para diagnóstico, sem registrar dados sensíveis
    desnecessários;
-   Proteção do modo administrativo por autenticação ou mecanismo de
    acesso a definir;
-   Integridade referencial e migrações versionadas do banco.

## 12. Modelo de dados inicial (a validar)

Entidades/tabelas sugeridas:

-   `products`: cadastro dos produtos;
-   `categories`: categorias;
-   `orders`: cabeçalho do pedido, pessoa quando aplicável, totais e
    situação;
-   `order_items`: fotografia dos dados comerciais do produto no momento
    da venda, quantidades e valores;
-   `payments`: recebimentos e respectivas formas, datas e responsáveis;
-   `stock_movements`: entradas, saídas e ajustes;
-   `item_cancellations`: cancelamentos, quantidades, motivo,
    responsável e decisão de estoque;
-   `users`: administradores/operadores, se houver autenticação
    individual;
-   `schema_migrations`: versão do esquema do banco.

Os nomes e campos finais devem ser definidos durante o desenho técnico.
O histórico do pedido não pode depender exclusivamente dos dados atuais
do cadastro do produto.

## 13. Organização sugerida do projeto Go

A estrutura definitiva deverá respeitar simplicidade e evitar abstrações
desnecessárias. Uma proposta inicial:

``` text
cantina/
├── cmd/
│   └── cantina/
│       └── main.go
├── internal/
│   ├── app/
│   ├── config/
│   ├── database/
│   ├── product/
│   ├── category/
│   ├── order/
│   ├── payment/
│   ├── stock/
│   ├── report/
│   └── admin/
├── web/
│   ├── admin/
│   ├── frontend/
│   └── assets/
├── migrations/
├── data/
├── go.mod
└── README.md
```

Esta estrutura é uma referência inicial, não uma exigência de criar
todos os pacotes antecipadamente. A implementação deve evoluir por
funcionalidades completas.

## 14. Etapas sugeridas de implementação

1.  Confirmar o modelo de execução e distribuição no Android.
2.  Criar estrutura Go, configuração e inicialização do SQLite.
3.  Implementar migrações e repositórios.
4.  Implementar categorias e cadastro de produtos com imagens.
5.  Implementar catálogo e carrinho do frontend.
6.  Implementar finalização de pedidos e baixa de estoque transacional.
7.  Implementar pagamentos em dinheiro, PIX e pendente.
8.  Implementar consulta e baixa administrativa de pendências.
9.  Implementar cancelamento de itens, auditoria e opção de devolução ao
    estoque.
10. Implementar relatórios.
11. Implementar backup/restauração e testes.
12. Empacotar, instalar e validar no tablet Android.

## 15. Decisões ainda pendentes

Antes da implementação, confirmar:

-   [ ] Execução no Android: APK, navegador com serviço Go local ou
    Termux;
-   [ ] Modelo de autenticação e perfis de acesso;
-   [ ] Se haverá um único tablet ou mais de um dispositivo;
-   [ ] Política de backup e local de armazenamento;
-   [ ] Política de reembolso/crédito quando um item já pago for
    cancelado;
-   [ ] Se pagamentos pendentes poderão ser parciais;
-   [ ] Se o sistema deverá imprimir comprovantes ou comandas (estudo
    em 17. Desenvolvimento futuro: impressora térmica).

## 16. Orientação para a IA de desenvolvimento

Tratar este documento e a imagem de referência como fontes de
requisitos. Antes de implementar, analisar as decisões pendentes e
apresentar uma proposta técnica compatível com Android, Go e SQLite.

Não introduzir dependências de serviços em nuvem para as operações
essenciais. Não remover histórico financeiro ou de estoque por exclusão
física. Implementar testes para concorrência, transações, cancelamentos,
devoluções ao estoque e baixa de pagamentos pendentes.

Priorizar uma solução pequena, clara, performática e fácil de manter.

## 17. Desenvolvimento futuro: impressora térmica

> **Status:** levantamento feito em 02/12/2026; **não implementado**.
> O sistema ainda não imprime nada.

### 17.1 Requisito da impressora

-   Térmica **não fiscal** compatível com o padrão **ESC/POS** (quase
    todas do mercado são).
-   Papel de **80 mm** (cupom mais legível, padrão de balcão) ou
    **58 mm** (menor e mais barata, suficiente para comprovante simples).

### 17.2 Formas de conexão com o tablet (ordem de preferência)

1.  **Rede (Wi-Fi ou cabo Ethernet no roteador)** --- recomendada se a
    cantina tiver um roteador Wi-Fi, mesmo sem internet.
    -   O servidor Go embutido no app envia o cupom direto para a
        impressora pela rede (ESC/POS na porta TCP 9100).
    -   Não exige código Android novo; é a forma mais simples e
        confiável.
    -   Exemplos (80 mm, conferir que é a **versão Ethernet/Wi-Fi**, não
        só USB): Elgin i9, Epson TM-T20X, Bematech MP-4200 TH.
2.  **Bluetooth** --- melhor opção se não houver roteador.
    -   Funciona só com o tablet; impressoras baratas e portáteis,
        geralmente 58 mm.
    -   Exemplos: Knup KP-1025, Goojprt PT-210, genéricas "MPT-II".
    -   Exige acrescentar ao APK código Java de Bluetooth (perfil serial)
        e uma ponte WebView → Java; parear a impressora uma vez nas
        configurações do Android.
    -   Desvantagem: a conexão às vezes cai e precisa reconectar.
3.  **USB (cabo OTG)** --- não recomendada.
    -   O Galaxy Tab S6 Lite tem uma única porta USB-C: com a impressora
        ligada, o tablet não carrega durante o uso.

### 17.3 Decisões pendentes antes de implementar

-   [ ] A cantina tem roteador Wi-Fi? (sim → impressora de rede; não →
    Bluetooth)
-   [ ] O que imprimir: comprovante do pedido para o cliente, ficha por
    item para retirada na cozinha e/ou fechamento do dia.
-   [ ] Largura do papel: 58 mm ou 80 mm.
