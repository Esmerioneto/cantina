# FRONTEND --- Sistema de Vendas da Cantina

> Documento complementar ao `PLANEJAMENTO.md`.\
> Escopo: especificação funcional e visual do frontend utilizado pelos
> operadores para registrar pedidos e vendas na cantina.\
> Plataforma-alvo: tablet Android, preferencialmente em orientação
> horizontal.\
> Direção visual: Dark Modern, conforme
> `referencia-visual-frontend-cantina.png`.

------------------------------------------------------------------------

## 1. Objetivo do frontend

O frontend é a tela operacional de vendas da cantina. Deve permitir que
uma pessoa registre pedidos com rapidez, usando principalmente toques na
tela, sem precisar navegar por formulários complexos.

A interface deve ser:

-   Simples de aprender e operar;
-   Rápida, com poucas ações para adicionar produtos e concluir um
    pedido;
-   Legível à distância normal de uso do tablet;
-   Adequada a períodos de movimento intenso;
-   Consistente em todas as telas;
-   Funcional offline, utilizando os dados locais disponibilizados pela
    aplicação Go;
-   Acessível por toque, sem depender de mouse ou teclado físico.

O frontend não deve conter funcionalidades administrativas completas.
Cadastro e edição de produtos, ajustes de estoque, consultas
administrativas e baixa de contas pendentes pertencem ao modo Admin.

## 2. Referência visual obrigatória

Utilizar como referência de design:

`referencia-visual-frontend-cantina.png`

A imagem deve ser consultada antes da implementação. Ela define a
direção visual geral: interface escura, menu lateral, catálogo de
produtos em cards, carrinho fixo à direita e destaque para o valor total
e para a finalização.

A implementação não deve ser uma cópia estática da imagem. Todos os
produtos, categorias, preços, quantidades, totais e estados devem ser
renderizados dinamicamente a partir dos dados da aplicação.

### 2.1 Identidade visual

Adotar uma identidade Dark Modern:

-   Fundo principal em grafite muito escuro;
-   Painéis e cards em tons de cinza-escuro;
-   Azul como cor de destaque para navegação e elementos ativos;
-   Amarelo ou tom quente para preços e informações de destaque;
-   Verde para ações positivas, confirmação e dinheiro;
-   Azul para PIX;
-   Laranja para pagamento posterior ou atenção;
-   Vermelho para exclusão, cancelamento e erros.

As cores devem manter contraste suficiente para leitura. Não utilizar
muitas cores simultaneamente. As cores de pagamento devem ter
significado consistente em toda a interface.

### 2.2 Tokens visuais sugeridos

Os valores abaixo são referências iniciais e poderão ser ajustados
durante a implementação:

  Elemento              Referência
  --------------------- ------------
  Fundo geral           `#111318`
  Fundo de painel       `#191D25`
  Fundo de card         `#202631`
  Bordas discretas      `#303846`
  Azul principal        `#2878E5`
  Azul claro            `#4A9BFF`
  Texto principal       `#F4F6F8`
  Texto secundário      `#A7B0BE`
  Preço                 `#F4C542`
  Sucesso / dinheiro    `#24B36B`
  PIX                   `#2589E8`
  Pagamento posterior   `#E99A35`
  Erro / cancelamento   `#E05252`

Centralizar as cores, espaçamentos, raios, sombras e tipografia em
variáveis CSS ou tokens de tema. Evitar valores repetidos e estilos
divergentes em cada componente.

### 2.3 Tipografia

-   Utilizar fonte sem serifa, de boa leitura em telas;
-   Priorizar legibilidade sobre efeitos decorativos;
-   Preços e total do pedido devem ter destaque;
-   Textos secundários podem ser menores, mas não devem ficar ilegíveis;
-   Evitar blocos longos de descrição no catálogo.

## 3. Estrutura principal da tela de vendas

A tela principal deve ser dividida em três regiões:

1.  Menu lateral de categorias;
2.  Área central do catálogo;
3.  Painel lateral do pedido/carrinho.

Em tablets na orientação horizontal, as três regiões devem ficar
visíveis simultaneamente sempre que a resolução permitir.

### 3.1 Cabeçalho

O cabeçalho deve conter:

-   Nome ou identificação da cantina;
-   Título da tela, como "Vendas" ou "Novo pedido";
-   Indicador discreto de estado da aplicação, quando útil;
-   Acesso para iniciar um novo pedido ou limpar o pedido atual, com
    confirmação quando houver itens no carrinho.

Não ocupar altura excessiva com o cabeçalho. A área de produtos e o
carrinho devem receber a maior parte do espaço disponível.

### 3.2 Menu lateral de categorias

Exibir categorias em uma coluna lateral, com ícone e nome.

Categorias iniciais sugeridas:

-   Todos;
-   Lanches;
-   Bebidas;
-   Salgados;
-   Doces;
-   Diversos.

As categorias reais devem vir do cadastro. A lista acima é apenas uma
sugestão inicial e não deve ser gravada como catálogo fixo.

Comportamento:

-   A categoria selecionada deve possuir destaque visual claro;
-   Ao tocar em uma categoria, filtrar os produtos da área central;
-   "Todos" deve exibir todos os produtos ativos;
-   Se uma categoria não possuir produtos disponíveis, apresentar uma
    mensagem amigável;
-   Se houver muitas categorias, permitir rolagem vertical dentro do
    menu;
-   Não permitir que a rolagem do menu mova toda a tela indevidamente.

### 3.3 Busca de produtos

Incluir campo de pesquisa visível na área do catálogo.

A busca deve:

-   Pesquisar pelo nome do produto;
-   Atualizar os resultados enquanto o operador digita, com pequena
    tolerância a digitação;
-   Respeitar a categoria selecionada ou permitir uma busca geral,
    conforme decisão de UX;
-   Exibir estado vazio quando não houver correspondências;
-   Ter ação clara para limpar a pesquisa.

Não exigir que o operador abra uma tela separada para pesquisar.

### 3.4 Grade de produtos

A área central deve apresentar os produtos em cards organizados em
grade.

Cada card deve mostrar:

-   Foto do produto;
-   Nome;
-   Preço;
-   Indicador de indisponibilidade ou falta de estoque, quando
    aplicável;
-   Ação visual para adicionar ao pedido.

Comportamento:

-   Tocar no card ou em sua ação principal adiciona uma unidade ao
    carrinho;
-   Adicionar novamente o mesmo produto incrementa sua quantidade no
    carrinho, sem criar linhas duplicadas;
-   O card deve fornecer feedback visual curto ao ser selecionado;
-   Produto inativo não deve aparecer;
-   Produto sem estoque deve aparecer como indisponível e não poderá ser
    adicionado, conforme a regra inicial de bloqueio de venda sem
    estoque;
-   Não exibir descrição longa no card; detalhes podem ser apresentados
    em uma área compacta ou popover, se necessário.

As fotos devem manter proporção consistente e usar enquadramento que não
distorça o produto. Se não houver foto, mostrar um placeholder
padronizado. Erros no carregamento de uma imagem não podem quebrar o
card ou a grade.

A grade deve ajustar a quantidade de colunas ao espaço disponível. Não
fixar uma quantidade de colunas que cause cards muito estreitos em
tablets menores.

### 3.5 Painel do pedido / carrinho

O carrinho deve ficar permanentemente visível à direita em telas
horizontais com espaço suficiente.

O painel deve conter:

-   Título "Pedido atual" ou "Carrinho";
-   Quantidade total de unidades;
-   Lista dos itens selecionados;
-   Controles de quantidade;
-   Subtotal de cada item;
-   Total geral;
-   Ação para remover item;
-   Ação para limpar o pedido;
-   Botão para avançar à finalização.

Cada linha do carrinho deve apresentar:

-   Nome do produto;
-   Preço unitário;
-   Quantidade;
-   Subtotal;
-   Botão `−`;
-   Botão `+`;
-   Ação de remover, quando aplicável.

Regras de interação:

-   `+` incrementa a quantidade, respeitando o estoque disponível;
-   `−` decrementa a quantidade;
-   Ao chegar a zero, remover o item ou solicitar confirmação, adotando
    um comportamento consistente;
-   O subtotal e o total são recalculados imediatamente;
-   Não permitir quantidade superior ao estoque disponível;
-   Se o estoque mudar entre a inclusão e a confirmação, validar
    novamente ao finalizar;
-   Limpar o pedido deve solicitar confirmação se houver itens.

O carrinho não deve desaparecer durante a navegação entre categorias. Em
telas menores, pode ser recolhido em um painel ou drawer, mas deve
manter um botão persistente com a quantidade de itens e o valor total.
Abrir o carrinho não deve apagar o estado atual.

## 4. Fluxo de finalização do pedido

Ao tocar em "Finalizar pedido", abrir uma etapa de revisão e pagamento.
Não concluir a venda imediatamente sem apresentar o resumo e a forma de
pagamento.

### 4.1 Resumo

Exibir:

-   Produtos;
-   Quantidades;
-   Preços unitários;
-   Subtotais;
-   Total geral.

Permitir voltar ao catálogo para corrigir o pedido sem perder os itens
selecionados.

### 4.2 Seleção da forma de pagamento

Apresentar três opções em botões grandes:

-   **Dinheiro** --- destaque verde;
-   **PIX** --- destaque azul;
-   **Depois** --- destaque laranja.

A opção selecionada deve ficar visualmente evidente. Não selecionar uma
opção silenciosamente por padrão.

### 4.3 Pagamento em dinheiro

Ao selecionar dinheiro:

-   Exibir resumo final;
-   Permitir confirmar a venda;
-   Registrar a forma de pagamento como `DINHEIRO`;
-   Registrar o pedido como pago, conforme as regras do backend.

Não é necessário implementar cálculo de troco nesta versão, a menos que
seja aprovado como requisito adicional.

### 4.4 Pagamento via PIX

Ao selecionar PIX:

-   Exibir resumo final;
-   Permitir confirmar a venda;
-   Registrar a forma de pagamento como `PIX`;
-   Registrar o pedido como pago, conforme as regras do backend.

Nesta versão, a seleção de PIX é apenas o registro da forma de
pagamento. Não presumir geração de QR Code, integração bancária ou
confirmação automática.

### 4.5 Pagamento posterior

Ao selecionar "Depois":

-   Exibir campo obrigatório "Nome da pessoa";
-   Informar de forma clara que o pedido ficará pendente para pagamento
    posterior;
-   Não permitir confirmação sem nome;
-   Preservar o nome digitado ao voltar para corrigir o pedido, sempre
    que possível;
-   Exibir novamente o total a ser registrado como pendente.

Após a confirmação, o pedido deverá ser registrado como pendente e o
estoque baixado normalmente pelo backend.

A interface deve informar que o pedido foi registrado como pendente, sem
sugerir que houve recebimento.

### 4.6 Confirmação de venda

Antes de enviar a confirmação, impedir cliques repetidos que possam
criar pedidos duplicados.

Durante o processamento:

-   Desabilitar temporariamente o botão de confirmação;
-   Mostrar indicador de processamento;
-   Não limpar o carrinho antes de receber confirmação de sucesso do
    backend;
-   Em caso de falha, manter os dados do pedido na tela e apresentar
    mensagem compreensível;
-   Não repetir automaticamente uma operação de criação sem mecanismo de
    idempotência.

Após sucesso:

-   Exibir confirmação visual;
-   Mostrar número ou identificador do pedido, se disponibilizado;
-   Informar forma e situação do pagamento;
-   Limpar o pedido atual;
-   Preparar a interface para uma nova venda.

## 5. Estados e mensagens da interface

A interface deve prever, no mínimo, os estados abaixo:

-   Carregando catálogo;
-   Catálogo carregado;
-   Catálogo vazio;
-   Pesquisa sem resultados;
-   Categoria sem produtos;
-   Produto indisponível;
-   Carrinho vazio;
-   Carrinho com itens;
-   Estoque insuficiente;
-   Finalização em andamento;
-   Pedido registrado com sucesso;
-   Falha ao registrar pedido;
-   Banco de dados ou serviço local indisponível.

Mensagens devem ser objetivas e orientar a próxima ação. Erros não devem
ser apresentados apenas por mudança de cor; utilizar texto e, quando
adequado, ícone.

## 6. Comportamento offline e comunicação

O frontend deve funcionar conectado ao serviço local Go e ao SQLite, sem
exigir internet.

A interface não deve acessar o SQLite diretamente. Todas as operações
devem passar pelas rotas, handlers ou camada de aplicação exposta pelo
backend Go.

O contrato de comunicação deve ser definido antes da implementação dos
componentes. Recomenda-se uma API HTTP local com respostas JSON, caso
seja escolhida a arquitetura de servidor local.

Operações essenciais:

-   Obter categorias;
-   Listar produtos ativos;
-   Pesquisar produtos;
-   Consultar disponibilidade de estoque;
-   Criar pedido;
-   Consultar resultado da criação do pedido.

A criação do pedido deve ser validada e executada no backend, que é a
autoridade para preço, estoque, totais e situação financeira. O frontend
não pode ser considerado fonte confiável desses valores.

Se o serviço local ficar indisponível, apresentar estado de erro e
permitir tentar novamente. Não simular sucesso nem descartar o carrinho.

## 7. Responsividade e uso em tablet

A prioridade é tablet Android em orientação horizontal.

Requisitos:

-   Aproveitar a largura da tela;
-   Manter menu, catálogo e carrinho visíveis quando houver espaço;
-   Permitir rolagem independente na lista de produtos e no carrinho;
-   Evitar rolagem horizontal da página;
-   Não posicionar botões importantes próximos demais às bordas;
-   Manter alvos de toque confortáveis, preferencialmente com pelo menos
    44--48 CSS px;
-   Usar espaçamento suficiente entre controles;
-   Evitar ações que dependam de hover;
-   Não depender de atalhos de teclado;
-   Garantir que diálogos e painéis caibam na área visível;
-   Considerar a abertura do teclado virtual ao preencher o nome da
    pessoa.

Em orientação vertical ou telas menores:

-   Reorganizar o catálogo para ocupar a largura principal;
-   Transformar o carrinho em drawer, painel expansível ou tela
    sobreposta;
-   Manter um botão fixo para abrir o carrinho, com quantidade e total;
-   Garantir acesso fácil à ação de finalizar.

A interface deve respeitar áreas seguras e barras do sistema Android,
conforme a tecnologia de renderização adotada.

## 8. Acessibilidade e usabilidade

-   Usar contraste adequado entre texto e fundo;
-   Não comunicar estado apenas por cor;
-   Utilizar rótulos claros nos botões;
-   Incluir nomes acessíveis para ícones;
-   Manter ordem lógica de foco;
-   Evitar textos muito pequenos;
-   Exibir feedback perceptível após ações;
-   Solicitar confirmação apenas para ações destrutivas ou difíceis de
    reverter;
-   Evitar animações longas ou efeitos que atrasem o atendimento.

## 9. Desempenho

O frontend deve ser leve e rápido em hardware Android modesto.

-   Evitar bibliotecas grandes sem necessidade;
-   Evitar carregar todas as imagens em resolução original;
-   Utilizar miniaturas otimizadas para os cards;
-   Carregar imagens sob demanda quando a grade for longa;
-   Evitar atualizações completas da tela após cada alteração no
    carrinho;
-   Atualizar apenas os componentes afetados;
-   Manter a pesquisa eficiente;
-   Não executar processamento pesado na thread principal da interface;
-   Evitar animações desnecessárias;
-   Tratar imagens ausentes ou inválidas sem bloquear o catálogo.

## 10. Componentes sugeridos

Organizar o frontend em componentes pequenos e reutilizáveis. Os nomes
abaixo são conceituais e podem ser adaptados à tecnologia escolhida:

``` text
SalesScreen
├── SalesHeader
├── CategorySidebar
├── ProductCatalog
│   ├── ProductSearch
│   ├── ProductGrid
│   │   └── ProductCard
│   └── CatalogEmptyState
├── OrderCart
│   ├── CartHeader
│   ├── CartItem
│   ├── CartTotals
│   └── CartActions
└── Checkout
    ├── OrderReview
    ├── PaymentMethodSelector
    ├── DeferredPaymentForm
    └── OrderConfirmation
```

Não criar componentes excessivamente genéricos. A separação deve
facilitar manutenção e testes, sem aumentar desnecessariamente a
complexidade.

## 11. Regras de integridade no frontend

O frontend deve respeitar as regras de negócio do backend:

1.  Não permitir adicionar produto inativo;
2.  Não permitir adicionar produto sem estoque, conforme política
    inicial;
3.  Não permitir quantidade maior que o estoque informado;
4.  Revalidar estoque ao finalizar;
5.  Não calcular ou definir o preço oficial por conta própria;
6.  Exigir nome para pagamento posterior;
7.  Não indicar pedido como pago quando estiver pendente;
8.  Não limpar carrinho em caso de falha;
9.  Prevenir envio duplicado de uma mesma confirmação;
10. Não realizar cancelamento de itens finalizados no frontend de vendas
    --- essa ação pertence ao Admin.

O backend deve repetir todas as validações críticas. A validação visual
serve para orientar o operador, não para garantir integridade.

## 12. Fora do escopo do frontend de vendas

Não implementar nesta interface:

-   Cadastro e edição de produtos;
-   Cadastro e edição de categorias;
-   Ajuste manual de estoque;
-   Consulta administrativa de contas pendentes;
-   Baixa de pagamentos posteriores;
-   Cancelamento de itens de pedidos finalizados;
-   Relatórios administrativos;
-   Gestão de usuários e permissões.

Essas funcionalidades pertencem ao modo Admin, descrito no planejamento
geral.

## 13. Critérios de aceite

O frontend será considerado funcional quando:

-   [ ] Exibir produtos ativos com foto, nome e preço;
-   [ ] Filtrar produtos por categoria;
-   [ ] Pesquisar produtos pelo nome;
-   [ ] Adicionar produtos ao carrinho;
-   [ ] Incrementar e decrementar quantidades;
-   [ ] Calcular subtotais e total corretamente;
-   [ ] Impedir seleção acima do estoque disponível;
-   [ ] Permitir revisar o pedido antes da confirmação;
-   [ ] Permitir selecionar dinheiro, PIX ou depois;
-   [ ] Exigir nome ao selecionar pagamento posterior;
-   [ ] Exibir claramente quando um pedido foi registrado como pendente;
-   [ ] Tratar falhas sem perder o carrinho;
-   [ ] Impedir envio repetido por toque duplo;
-   [ ] Adaptar-se ao tablet horizontal e a telas menores;
-   [ ] Manter o padrão visual da imagem de referência;
-   [ ] Funcionar sem conexão com a internet, utilizando o serviço
    local;
-   [ ] Não executar operações administrativas indevidas.

## 14. Instruções para a IA de desenvolvimento

Antes de implementar:

1.  Ler este documento e o `PLANEJAMENTO.md`;
2.  Abrir e analisar `referencia-visual-frontend-cantina.png`;
3.  Confirmar a tecnologia de interface e o modelo de execução no
    Android, caso ainda não tenham sido definidos;
4.  Identificar os contratos da API Go ou propor os contratos
    necessários antes de criar chamadas fictícias;
5.  Apresentar uma estrutura de componentes coerente com a tecnologia
    aprovada.

Durante a implementação:

-   Priorizar fidelidade à direção visual aprovada;
-   Implementar todos os estados e interações descritos;
-   Utilizar dados reais da API, não produtos fixos de demonstração na
    versão final;
-   Não introduzir dependências externas para funções essenciais;
-   Não alterar regras de negócio definidas no planejamento geral;
-   Criar testes para carrinho, cálculo de totais, validação de
    quantidade, seleção de pagamento e tratamento de falhas;
-   Validar a interface em um tablet Android real ou em emulador com
    dimensões equivalentes.

Se uma decisão ainda estiver pendente, documentar a dúvida e solicitar
aprovação em vez de assumir silenciosamente uma arquitetura ou regra de
negócio.
