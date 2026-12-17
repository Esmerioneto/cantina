# Manual do Sistema Cantina

Sistema de vendas da cantina, feito para rodar **num tablet Android**, sem internet.
Tudo fica no próprio tablet: produtos, estoque, pedidos, pagamentos e relatórios.

O sistema tem duas áreas:

| Área | Para quem | O que faz |
|---|---|---|
| **Vendas** | quem atende no balcão | monta o pedido, aplica desconto, recebe (Dinheiro, PIX) ou deixa para pagar depois |
| **Admin** | responsáveis pela cantina | produtos, estoque, pedidos, pendências, relatórios, usuários e backup |

**O que o sistema não faz**

- **O PIX não tem integração com banco nem com nenhuma instituição financeira.** O sistema não gera cobrança
  nem confirma o recebimento sozinho. Quem está no balcão confere se o PIX chegou (no celular ou no extrato)
  e só então confirma a venda. Os dados de pagamento ficam no sistema apenas para conferência e relatórios.
- **Não há ligação com impressora**, nem fiscal nem não fiscal. O sistema não emite cupom nem nota fiscal.
  Os relatórios saem em PDF (seção 8.4).

---

## Sumário

1. [Instalação no tablet](#1-instalação-no-tablet)
2. [Primeiro acesso](#2-primeiro-acesso)
3. [Usuários e níveis de acesso](#3-usuários-e-níveis-de-acesso)
4. [Cadastro: categorias e produtos](#4-cadastro-categorias-e-produtos)
5. [Estoque](#5-estoque)
6. [Tela de vendas](#6-tela-de-vendas)
7. [Pedidos, cancelamentos e pendências](#7-pedidos-cancelamentos-e-pendências)
8. [Relatórios](#8-relatórios)
9. [Backup](#9-backup)
10. [Atualizar o aplicativo](#10-atualizar-o-aplicativo)
11. [Problemas comuns](#11-problemas-comuns)
12. [Anexo técnico (computador)](#12-anexo-técnico-computador)

---

## 1. Instalação no tablet

### 1.1 Requisitos

- Tablet Android **10 ou mais novo**, com processador de 64 bits (praticamente todos os tablets atuais;
  testado no Samsung Galaxy Tab S6 Lite).
- O arquivo **`Cantina.apk`**.
- Internet **não** é necessária para usar o sistema.

### 1.2 Copiar o APK para o tablet

Use um destes caminhos:

- **Cabo USB:** ligue o tablet no computador, escolha “Transferir arquivos” na notificação do tablet e copie
  `Cantina.apk` para a pasta **Download**.
- **WhatsApp / e-mail / Google Drive:** envie o arquivo para você mesmo e baixe no tablet.

### 1.3 Instalar

1. No tablet, abra o app **Meus Arquivos** (ou **Arquivos**) → **Download** → toque em **Cantina.apk**.
2. Na primeira vez, o Android avisa que o app de arquivos não tem permissão para instalar aplicativos.
   Toque em **Configurações** → ative **Permitir desta fonte** → volte.
3. Toque em **Instalar**.
4. Se aparecer um aviso do **Play Protect** (“app não verificado”), toque em **Mais detalhes** →
   **Instalar mesmo assim**. O aviso aparece porque o app não vem da Play Store.
5. Ao terminar, toque em **Abrir**. O ícone **Cantina** fica na tela de apps.

### 1.4 Ao abrir pela primeira vez

- O Android pede permissão para **enviar notificações**: toque em **Permitir**.
  Enquanto o app está aberto aparece a notificação **“Cantina em execução”**. Ela mantém o sistema
  funcionando em segundo plano e não deve ser dispensada.
- A tela aparece **em tela cheia e na horizontal**.
- Nos primeiros segundos pode aparecer um aviso de que o sistema está iniciando. A tela de login aparece em seguida.

### 1.5 Recomendações para o tablet

- **Bateria:** em *Configurações → Aplicativos → Cantina → Bateria*, escolha **Sem restrições**.
  Assim o Android não fecha o sistema no meio do atendimento.
- **Tela:** aumente o tempo até a tela apagar (*Configurações → Tela → Tempo limite da tela*).
- **Atalho:** arraste o ícone **Cantina** para a tela inicial.
- O app **não abre sozinho** quando o tablet liga. Abra pelo ícone.

> ⚠ **Desinstalar o app apaga todos os dados** (produtos, pedidos, usuários).
> Antes de desinstalar ou trocar de tablet, faça um **Backup** (seção 9).

---

## 2. Primeiro acesso

1. Abra o app. Aparece a tela de login das **Vendas**.
2. Toque em **⚙ Ir para o Admin**.
3. Como ainda não existe nenhum usuário, aparece **Primeiro acesso**:
   informe **Usuário**, **Senha** (mínimo 4 caracteres) e repita a senha → **Criar administrador**.
4. Você entra no Admin. Agora:
    - cadastre as **Categorias** (seção 4.1);
    - cadastre os **Produtos** (seção 4.2);
    - ou, para testar, vá em **Produtos → Carregar produtos de teste**, que cria categorias e produtos de
     exemplo com fotos;
    - crie os usuários de quem vai vender (seção 3).
5. Para ir às vendas, toque em **🛒 Vendas** no menu do Admin.

> Guarde a senha do administrador. Se ela for esquecida, veja a seção 11.

---

## 3. Usuários e níveis de acesso

**Admin → Usuários**

Cada pessoa tem o seu usuário e um destes níveis:

| Nível | Vendas | Admin |
|---|---|---|
| **Somente vendas** | ✔ | ✘ |
| **Administrador** | ✔ | ✔ |

- **Novo usuário:** preencha Nome, Nível de acesso e Senha (duas vezes) → **Criar usuário**.
- **Trocar senha…**: abre os campos de nova senha daquele usuário.
- **Nível de acesso:** mude no seletor da linha e toque em **Salvar**. Vale na hora.
- **Desativar / Reativar:** um usuário desativado não entra mais e é desconectado na hora.
  Os pedidos que ele fez continuam no histórico.
- Você não consegue desativar nem rebaixar a si mesmo. Assim o sistema nunca fica sem administrador.

**Login**

- A tela de **Vendas** pede login. Cada pedido registra **quem vendeu**.
  O login das vendas **continua valendo** mesmo se o app for fechado ou o tablet reiniciado.
  Para trocar de pessoa no balcão, toque em **Sair** no topo da tela de vendas.
- O **Admin** pede login separado. A sessão dura até 8 horas e termina quando o app é reiniciado.

---

## 4. Cadastro: categorias e produtos

### 4.1 Categorias

**Admin → Categorias**

- **Ícone:** um emoji (ex.: 🍔 🥤 🥟 🍰 ⭐). Ele aparece no menu lateral da tela de vendas.
- **Nome** e **Ordem:** a ordem define a posição no menu (menor primeiro).
- **Ativa:** desmarcada, a categoria **e todos os seus produtos** somem da tela de vendas.
- Use a última linha para **Adicionar** uma categoria nova. Para alterar uma existente, edite e toque em **Salvar**.

### 4.2 Produtos

**Admin → Produtos → + Novo produto** (ou toque num produto para editar)

| Campo | Observação |
|---|---|
| Nome | aparece no cartão da tela de vendas |
| Descrição | opcional |
| Categoria | obrigatória |
| Preço (R$) | ex.: `12,50` |
| Estoque inicial | só no cadastro; depois use a movimentação de estoque (seção 5) |
| Foto | toque para escolher uma imagem do tablet; marque **remover foto** para tirar a foto atual |
| Ativo | desmarcado, o produto some das vendas e o histórico é mantido |

> Nada é apagado no sistema. Produtos e categorias são **desativados**.
> Os pedidos antigos guardam o nome e o preço da época da venda.

---

## 5. Estoque

**Admin → Produtos → (produto) → Movimentação**

- **Entrada (compra/reposição):** soma ao estoque.
- **Ajuste manual:** escolha **Somar** ou **Subtrair**. O **Motivo** é obrigatório (ex.: “quebra”, “contagem”).
- O **Histórico de estoque** mostra cada movimentação: data, tipo, quantidade, origem (venda,
  cancelamento, entrada, ajuste) e quem fez.

Regras automáticas:

- Cada venda baixa o estoque na hora.
- Não é possível vender mais do que há em estoque. Produto com estoque zero aparece **Esgotado** nas vendas.
- Ao cancelar um item (seção 7.2), você escolhe se ele **volta ao estoque**.

---

## 6. Tela de vendas

### 6.1 Visão geral

- **Topo:** data, hora, situação (**● Conectado**), usuário logado, **Sair** e **⚙ Admin**
  (o botão Admin só aparece para administradores).
- **Esquerda:** categorias (**Todos** mostra tudo).
- **Centro:** produtos com foto e preço, e a **pesquisa** por nome.
- **Direita:** **Seu Pedido**, com itens, total, forma de pagamento e os botões
  **Cancelar Pedido** e **Finalizar Venda**.

### 6.2 Montar o pedido

1. Toque no produto para adicionar. Cada toque soma uma unidade, e o número aparece no cartão.
2. No pedido, use **−** e **+** para mudar a quantidade e **✕** para tirar o item.
3. **Cancelar Pedido** limpa o carrinho, depois de pedir confirmação.

### 6.3 Descontos

- **No item:** toque em 🏷 ao lado do item.
- **No pedido inteiro:** toque em 🏷 ao lado do total.
- Escolha **R$ valor** (ex.: `2,50`) ou **% percentual** (ex.: `10`) → **Aplicar**.
  **Remover** tira o desconto.
- O desconto nunca pode zerar o pedido.

### 6.4 Finalizar a venda

1. Toque em **✔ Finalizar Venda**. Abre **Revisar pedido**, com itens, descontos e total.
2. Escolha a forma de pagamento:

#### 💵 Dinheiro: cálculo do troco

1. Toque em **Confirmar venda**. Abre **Pagamento em dinheiro**.
2. Informe o **Valor recebido**: use os atalhos **Valor exato**, **R$ 5**, **R$ 10**,
   **R$ 20**, **R$ 50**, **R$ 100**, **R$ 200** (aparecem só as cédulas maiores que o total) ou toque no campo
   para digitar o valor. A janela abre sem o teclado, para ele não cobrir o troco e o botão de confirmar.
3. O **Troco** aparece em verde. Se o valor não cobrir o total, aparece **“Faltam R$ X”** em vermelho e
   não é possível confirmar.
4. Toque em **Confirmar venda**. A tela final mostra **Recebido** e **Troco**.

> O valor recebido e o troco servem só para conferência no balcão. Eles não ficam gravados no pedido.

#### ◆ PIX

Confira no celular ou no extrato se o PIX chegou e só então toque em **Confirmar venda**.
O sistema **não** consulta o banco: a confirmação é feita por quem está no balcão.

#### 🕒 Depois (fiado / pagamento posterior)

1. Informe o **Nome da pessoa** (obrigatório).
2. Toque em **Registrar como pendente**. O pedido fica **PENDENTE** até alguém dar baixa no Admin (seção 7.3).

Após confirmar, aparece **Pedido nº X registrado**. Toque em **Nova venda** para o próximo atendimento.

### 6.5 Segurança da venda

- Um toque duplo no botão não cria pedido duplicado.
- Se aparecer **“Sem resposta do sistema local”**, os itens são mantidos. Toque em confirmar de novo:
  o sistema reconhece o mesmo pedido e não duplica.
- Se o estoque acabar enquanto o pedido é montado (por exemplo, por uma venda em outra sessão), o sistema avisa
  e ajusta o carrinho antes de confirmar.
- **⚠ Serviço local indisponível** no topo indica que o sistema ainda está iniciando ou foi fechado.
  Aguarde alguns segundos ou feche e abra o app.

---

## 7. Pedidos, cancelamentos e pendências

### 7.1 Consultar pedidos

**Admin → Pedidos**

Filtre por período (**De / Até**), **Situação** (Pago / Pendente) e **Nome**. A lista mostra até 300 pedidos,
dos mais recentes para os mais antigos. Toque no número do pedido para ver os detalhes: itens, descontos,
cancelamentos, pagamento e quem vendeu.

### 7.2 Cancelar itens ou o pedido inteiro

Na página do pedido:

- **Cancelar…** (na linha do item): informe a **quantidade**, o **motivo** e se **devolve ao estoque**
  → **Confirmar cancelamento**.
- **Cancelar pedido inteiro…**: cancela tudo o que ainda é válido, com motivo e escolha de estoque.

O que acontece com o dinheiro:

| Situação do pedido | Efeito do cancelamento |
|---|---|
| **Pago** | o valor vira **crédito a devolver** à pessoa (aparece nos relatórios). A devolução em si é feita fora do sistema. |
| **Pendente** | o valor é **abatido** da dívida. Se tudo for cancelado, a dívida é zerada. |

O pagamento original nunca é alterado. Todo cancelamento fica registrado com data, motivo e responsável.

### 7.3 Receber um pedido “Depois” (dar baixa)

- **Admin → Pendentes** lista quem deve: pessoa, nº de pedidos, data do mais antigo e valor em aberto.
  Use **Pessoa** para buscar e **Ver pedidos** para abrir os pedidos da pessoa.
- No pedido pendente, escolha a **Forma recebida** (Dinheiro ou PIX) → **Registrar recebimento**.
- A baixa quita o valor integral em aberto. Não há pagamento parcial.

---

## 8. Relatórios

**Admin → Relatórios**. Todos os relatórios usam um período **De / Até** (padrão: hoje) e o botão **Atualizar**.

### 8.1 Resumo

- Pedidos, descontos, valor vendido, cancelamentos e valor líquido do período, e quanto disso ainda está pendente.
- **Recebido no período** (pela data do pagamento): Dinheiro, PIX, total, recebimentos de pedidos antigos e
  créditos a devolver.
- **Total em aberto hoje**, somando todas as datas.
- Vendas por produto, cancelamentos, posição atual de estoque e movimentações de estoque.

### 8.2 Vendas por pedido

Todos os pedidos do período, agrupados por dia, com:
preço de tabela, desconto, vendido, cancelado, líquido, forma de pagamento, situação, pessoa e vendedor.
Mostra o total de cada dia e o total do período.

### 8.3 Pedidos “Depois”

Somente pedidos “Depois” criados no período, com o filtro **Pessoa**.
Mostra o total comprado, **já pago** e **ainda pendente**, por pedido, por dia e no período.

### 8.4 Compartilhar em PDF

Em **Vendas por pedido** e **Pedidos “Depois”**, toque em **📤 Compartilhar PDF**.
O tablet gera o PDF do período mostrado e abre o **Compartilhar** do Android (WhatsApp, e-mail, Drive…).

- Arquivos: `vendas_AAAA-MM-DD.pdf` e `pedidos-depois_AAAA-MM-DD_a_AAAA-MM-DD.pdf`.
- O PDF **não** fica salvo na pasta Download. Para guardar, envie para você mesmo ou salve no Drive.
- Se aparecer **“Sessão do admin encerrada”**, entre no Admin de novo e repita.
- No computador há também o botão **🖨 Imprimir**. Ele não aparece no tablet, porque o tablet não imprime.

---

## 9. Backup

**Admin → Backup**

### 9.1 Fazer backup

- Toque em **⬇ Baixar backup**. O sistema gera **`cantina-backup-AAAA-MM-DD-HHMM.zip`** com o banco de dados
  completo e as fotos.
- No tablet, o arquivo vai para a pasta **Download**, e aparece a mensagem “Backup salvo em Download”.
- O backup pode ser feito com o sistema em uso.

**Rotina recomendada**

1. Faça backup **ao fim de cada dia de vendas**.
2. **Copie o arquivo para fora do tablet** (Google Drive, WhatsApp para você mesmo, computador).
   Um backup que fica só no tablet não protege contra perda ou quebra do aparelho.

### 9.2 Restaurar backup (no tablet)

> ⚠ Restaurar **substitui todos os dados atuais** pelos do backup.
> Pedidos, produtos e usuários criados depois daquele backup deixam de aparecer.

1. Coloque o arquivo `.zip` do backup no tablet, por exemplo na pasta **Download**.
2. **Admin → Backup → Restaurar backup** → **Escolher arquivo** → selecione o `.zip`.
3. Marque **“Entendo que os dados atuais serão substituídos…”** → toque em **Restaurar backup**.
4. O sistema confere o arquivo antes de mudar qualquer coisa. Se o arquivo não for um backup da Cantina,
   ou se o backup não tiver nenhum administrador ativo, aparece um aviso e **nada é alterado**.
5. Com o arquivo aprovado, aparece **“Restaurando o backup…”** e o sistema reinicia sozinho, em poucos segundos.
6. A tela de login volta. Entre com um usuário e senha **que existam no backup restaurado**.
   Na tela de vendas, todos precisam entrar de novo.

Segurança:

- Somente **Administradores** podem restaurar.
- Os dados que existiam antes **não são apagados**. Eles ficam guardados no tablet, numa pasta
  `antes-da-restauracao-<data>`, e o desenvolvedor pode recuperá-los se necessário.
- Se a restauração falhar no meio, o sistema volta automaticamente aos dados anteriores.

**Trocar de tablet:** instale o app no tablet novo (seção 1), crie um administrador qualquer no primeiro
acesso e restaure o backup do tablet antigo (seção 9.2).

### 9.3 Restaurar no computador

Com o sistema parado (ver seção 12):

```sh
./cantina restaurar cantina-backup-AAAA-MM-DD-HHMM.zip
```

Os dados que existiam antes são guardados em `data/antes-da-restauracao-<data>`.

---

## 10. Atualizar o aplicativo

1. Copie o novo **Cantina.apk** para o tablet (como na seção 1.2).
2. Toque no arquivo → **Atualizar**.
3. **Os dados são mantidos.** Não é preciso desinstalar.

> Se aparecer **“App não instalado”** ou **“pacote em conflito”**, o APK foi gerado com outra chave de assinatura.
> **Não desinstale**, porque desinstalar apaga os dados. Fale com o desenvolvedor.

A versão instalada aparece em **Admin → Sobre**.

---

## 11. Problemas comuns

| Problema | O que fazer |
|---|---|
| Tela de vendas mostra **⚠ Serviço local indisponível** | Aguarde alguns segundos. Se continuar, feche o app (botão de apps recentes → deslizar) e abra de novo. |
| App fecha sozinho ou perde a conexão depois de um tempo | Ajuste a bateria do app para **Sem restrições** (seção 1.5) e não dispense a notificação “Cantina em execução”. |
| Produto não aparece nas vendas | Verifique se o produto **e** a categoria estão **ativos** e se há estoque (sem estoque aparece **Esgotado**). |
| Não consigo vender a quantidade desejada | O estoque é menor. Registre uma **Entrada** de estoque (seção 5). |
| Vendedor não consegue entrar no Admin | Usuários **Somente vendas** não têm acesso. Um administrador pode mudar o nível em **Usuários**. |
| Esqueci a senha de um usuário | Outro administrador usa **Usuários → Trocar senha…**. |
| Esqueci a senha do **único** administrador | No computador, com o banco do tablet: `./cantina usuario NOME NOVASENHA`. Fale com o desenvolvedor. |
| “Sessão do admin encerrada” ao gerar PDF | Entre no Admin de novo e repita. |
| Restauração recusada: “não é um backup válido” | Confira se escolheu o arquivo `cantina-backup-….zip` gerado em **Backup**, e não outro arquivo. |
| Depois de restaurar, minha senha não funciona | Use um usuário e senha que existiam **no backup**. |
| Vendeu errado | **Admin → Pedidos → (pedido) → Cancelar…** (seção 7.2). |

---

## 12. Anexo técnico (computador)

Esta seção é para quem gera o APK ou roda o sistema num computador.

### 12.1 Rodar no computador (Linux / Windows / macOS)

```sh
go build -o cantina .
./cantina usuario admin minhasenha   # cria/atualiza administrador
./cantina                            # vendas → http://127.0.0.1:8080
./cantina admin                      # admin  → http://127.0.0.1:8081
./cantina restaurar backup.zip       # restaura um backup (sistema parado)
./cantina demo                       # produtos de teste
```

Opções: `-data DIR` (pasta do banco, fotos e `cantina.log`; padrão `./data`), `-addr HOST:PORTA`,
`-sem-navegador`.

### 12.2 Gerar o APK

Requer Go, JDK e Android SDK (build-tools e platform). Não usa Gradle.

```sh
android/build.sh               # gera android/Cantina.apk
adb install -r android/Cantina.apk   # instala/atualiza via cabo USB (depuração USB ligada)
```

> **Guarde `android/cantina.jks` e `android/cantina.jks.senha`** em local seguro, com cópia fora do computador.
> Sem esses arquivos não é possível **atualizar** o app instalado. Seria preciso desinstalar, e desinstalar
> apaga os dados do tablet.

### 12.3 Instalar via cabo (adb)

1. No tablet: *Configurações → Sobre o tablet → Informações do software* → toque 7 vezes em
   **Número de compilação** para liberar as **Opções do desenvolvedor**.
2. *Configurações → Opções do desenvolvedor* → ative **Depuração USB**.
3. Ligue o cabo e aceite a autorização no tablet.
4. No computador: `adb devices` (o tablet deve aparecer como `device`) e `adb install -r android/Cantina.apk`.

### 12.4 Onde ficam os dados

- **Tablet:** área privada do app (inacessível a outros apps; apagada ao desinstalar).
- **Computador:** pasta `data/` (`cantina.db`, `images/`, `cantina.log`).

---

### 12.5 Licença, créditos e novas funcionalidades

- O Sistema Cantina é **software livre e gratuito**, sob a licença **Apache 2.0** (arquivo `LICENSE`).
  Código-fonte: https://github.com/Esmerioneto/cantina
- Para pedir uma funcionalidade nova, entre em contato com o autor (**Admin → Sobre**).
- Também é permitido implementar mudanças no código-fonte. Nesse caso, **os devidos créditos devem ser
  atribuídos ao autor**: cópias e versões modificadas precisam manter o aviso do arquivo `NOTICE`.
- O sistema é fornecido **sem garantia**: o autor não se responsabiliza por bugs, erros de cálculo, perda de dados
  ou qualquer prejuízo financeiro. Confira o caixa, confirme cada PIX e faça backup diário. Texto completo em
  `TERMO-DE-RESPONSABILIDADE.md`.
- Doações são opcionais: chave PIX **(21) 98653-0487**, com a descrição “Doação pelo software da cantina”.

---

*Sistema Cantina, Copyright 2026 Esmerio Gomes da Silva Neto. Contato em **Admin → Sobre**.*
