# Cantina — sistema de vendas

Sistema Cantina, Copyright 2026 Esmerio Gomes da Silva Neto. Licença Apache 2.0 (`LICENSE`); cópias e versões modificadas devem manter o aviso de `NOTICE` e os créditos ao autor. Uso sem garantia e sem responsabilidade do autor por danos: veja [TERMO-DE-RESPONSABILIDADE.md](TERMO-DE-RESPONSABILIDADE.md).

Um único executável Go + SQLite (puro Go, sem CGO), totalmente offline.
Requisitos em `planejamento/`. **Manual de uso e instalação no tablet: [MANUAL.md](MANUAL.md).**

## Uso

```sh
go build -o cantina .
./cantina usuario admin minhasenha   # cria/atualiza administrador
./cantina admin                      # admin  → http://127.0.0.1:8081
./cantina                            # vendas → http://127.0.0.1:8080
./cantina restaurar backup.zip       # restaura um backup (com o sistema parado)
./cantina demo                       # cria categorias e produtos de teste (fotos embutidas)
```

**Usuários e níveis de acesso** (admin → Usuários):

- **Administrador** entra nas vendas e no admin.
- **Somente vendas** entra só na tela de vendas.
- A tela de vendas também pede login, e cada pedido registra quem vendeu.
- `./cantina usuario NOME SENHA` cria o usuário ou troca a senha, e sempre o deixa como Administrador ativo. Use para recuperar o acesso.

Ao iniciar, o navegador abre sozinho na tela certa (desligue com `-sem-navegador`).

Flags: `-data DIR` (padrão `./data`: banco, fotos e `cantina.log`), `-addr HOST:PORTA`.
Vendas e admin podem rodar ao mesmo tempo (dois processos, mesmo banco em WAL).

Primeiro uso: crie o usuário, abra o admin, cadastre categorias (ícone = emoji) e produtos.

## APK (recomendado)

```sh
android/build.sh            # gera android/Cantina.apk (inclui o servidor Go arm64)
adb install -r android/Cantina.apk
```

- O app inicia o servidor (`cantina app`: vendas :8080 + admin :8081) num serviço em primeiro plano
  (notificação “Cantina em execução”) e mostra a tela de vendas em tela cheia, na horizontal.
- Não inicia junto com o tablet; abre pelo ícone.
- Primeiro acesso: botão **⚙ Admin** → criar administrador → Produtos → “Carregar produtos de teste” (opcional).
- Dados ficam na área privada do app (desinstalar apaga tudo; faça Backup antes). Backup do admin salva o zip em Download; **Admin → Backup → Restaurar** aplica um zip (confere o arquivo, reinicia o servidor e guarda os dados anteriores em `antes-da-restauracao-*`).
- **Guarde `android/cantina.jks` e `android/cantina.jks.senha`**: sem eles não é possível atualizar o app instalado
  (seria preciso desinstalar e perder os dados).

## Android via Termux (alternativa; decisões assumidas — revisar)

O planejamento deixava pendentes algumas decisões; adotei o caminho mais simples, fácil de trocar:

| Pendência | Decisão adotada |
|---|---|
| Execução no Android | Serviço HTTP Go local + navegador do tablet. Rodar via **Termux** (ver abaixo). Para tela cheia, “Adicionar à tela inicial” no Chrome. |
| Autenticação | Admin com usuário/senha (PBKDF2), sessão em memória por 8h. Tela de vendas sem login. Ambos escutam só em `127.0.0.1`. |
| Um ou mais tablets | Um tablet. Para vários, usar `-addr 0.0.0.0:8080` na rede local (admin continua local). |
| Backup | Admin → Backup baixa um `.zip` (banco consistente via `VACUUM INTO` + fotos). Política/destino: manual. |
| Cancelamento de item já pago | Registrado como **crédito a devolver** (aparece nos relatórios); recebimento original nunca é alterado. A forma de devolver fica fora do sistema. |
| Pagamento parcial | Não: a baixa quita o valor líquido integral. |
| Impressão | Não implementada. |

### Gerar o executável para o tablet

```sh
# tablets 64 bits (a grande maioria)
CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -ldflags="-s -w" -o cantina-android .
# tablets antigos 32 bits
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o cantina-android .
```

No tablet: `uname -m` no Termux mostra `aarch64` (64 bits) ou `armv7l`/`armv8l` (32 bits).

### Instalar e rodar no Termux

1. Instale o **Termux** pelo F-Droid (a versão da Play Store está desatualizada) e, opcionalmente, **Termux:API** e **Termux:Boot**.
2. No Termux: `termux-setup-storage` e `pkg install termux-api`.
3. Copie `cantina-android` (e a pasta `planejamento/demo`, se quiser os produtos de teste) para `Download` do tablet.
4. No Termux:
   ```sh
   mkdir -p ~/cantina && cd ~/cantina
   cp ~/storage/downloads/cantina-android ./cantina && chmod +x cantina
   ./cantina usuario admin SENHA
   ./cantina admin -sem-navegador &
   ./cantina
   ```
   Os dados ficam em `~/cantina/data` (fora do armazenamento compartilhado, onde o SQLite não funciona bem).
5. No Chrome, menu → “Adicionar à tela inicial” em `http://127.0.0.1:8080` para abrir em tela cheia.
6. Para iniciar sozinho ao ligar: crie `~/.termux/boot/cantina` com
   `cd ~/cantina && termux-wake-lock && ./cantina admin -sem-navegador & cd ~/cantina && ./cantina -sem-navegador`
   e dê `chmod +x` nele.

## Regras implementadas

- Pedido, itens, pagamento e baixa de estoque numa única transação; estoque revalidado na confirmação; preço sempre do banco.
- `client_ref` gerado no tablet torna a criação idempotente (toque duplo / reenvio após falha de rede não duplica).
- Cancelamento parcial de item com motivo, responsável e escolha explícita de devolver ao estoque; `CHECK` no banco impede cancelar mais que o vendido e `UNIQUE(cancellation_id)` impede devolução dupla.
- Nada é apagado: produtos/categorias são desativados; pedidos guardam nome e preço da época.
- Migrações versionadas em `db.go` (`schema_migrations`).

## Testes

```sh
go test -race ./...                      # pedidos, concorrência, baixa, cancelamentos, relatório, estoque
node --test web/sales/cart.test.mjs      # carrinho, totais, limite de estoque, formatação
```

## Arquivos

`main.go` (CLI + API de vendas) · `store.go` (regras de negócio) · `report.go` · `admin.go` (telas admin, fotos, backup) ·
`db.go` (esquema) · `web/sales/` (tela de vendas, JS puro) · `web/admin/` (templates).
