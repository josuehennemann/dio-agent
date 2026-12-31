# Laboratório de segurança

Um login, um crawler e um cliente de API, nas versões vulnerável e segura, e os servidores hostis para atacá-los. Só usa a biblioteca padrão do Go, e os servidores escutam apenas em `127.0.0.1`.

> ⚠️ Os programas `*-vulnerable` têm falhas de propósito. Não reaproveite esse código nem o aponte para sites reais.

## Como rodar

Você precisa do Go 1.24 ou mais novo e do `make`. As portas 8081, 8082 e 8083 devem estar livres.

```
make build    # compila tudo em bin/
make test     # testa as versões seguras
make hostile  # sobe os servidores hostis; deixe rodando
```

Em outro terminal, dentro de `lab/`:

```
make crawler-vulnerable
make crawler-secure
make api-vulnerable
make api-secure
```

O login não precisa do `hostile`. Rode cada versão, digite `admin' --` como usuário e qualquer senha:

```
make login-vulnerable
make login-secure
```

Olhe também o terminal do `hostile`: ele avisa quando o serviço interno é acessado e quando o atacante recebe dados.

## O que observar

**Login**

| Entrada | Versão vulnerável | Versão segura |
|---|---|---|
| Usuário `admin' --` | O `--` transforma a checagem da senha em comentário | O texto vai inteiro como parâmetro |
| Senha | Vai em texto puro dentro do SQL | Não vai ao banco; é comparada com um hash |

**Crawler**

| Ataque | Versão vulnerável | Versão segura |
|---|---|---|
| `/news` redireciona para o serviço interno | Lê e guarda a senha | Recusa sair do escopo |
| `/promo` tem SQL no título | O título muda o comando | O título vai como parâmetro |
| `/bomb` tem poucos KB que viram 50 MB | Carrega tudo na memória | Para em 1 MB |
| `/trap/1` tem sempre uma próxima página | Segue até o servidor parar | Para na profundidade 3 |
| `/contact` tem um e-mail | Guarda sem precisar | Não coleta |

**Cliente de API**

| Cenário | Versão vulnerável | Versão segura |
|---|---|---|
| `sqli`: SQL no nome da empresa | O nome muda o comando | O nome vai como parâmetro |
| `invalid`: limite de crédito absurdo | Aceita | Recusa pela regra de negócio |
| `redirect`: manda para o atacante | Entrega a chave e o documento | Não segue |
| `slow`: demora 5 segundos | Espera o tempo que for | Desiste em 2 segundos |
| `bomb`: resposta de 50 MB | Carrega tudo na memória | Para em 64 KB |

## Simplificações

- **Banco de mentira.** O Go não traz driver de banco. O pacote `internal/labdb` só imprime o SQL e os parâmetros, sem executar nada. Isso basta para ver se o dado externo mudou o comando. Como não há usuários, o login sempre responde `false`: a evidência é o SQL impresso.
- **Armadilha com fim.** `/trap` para na página 200, para o exemplo vulnerável terminar.
- **HTTP em vez de HTTPS.** O cliente seguro só aceita HTTP em `127.0.0.1`.
- **Exceção de IP.** O crawler seguro bloqueia IPs internos, exceto o do site do laboratório.
- **HTML com expressão regular.** Serve para estas páginas simples. Em um projeto real, use um parser de HTML.
- **Login mínimo.** Um login real também limita tentativas e leva o mesmo tempo para usuário existente e inexistente.
- **Sem `robots.txt` nem intervalo entre acessos.** Um crawler real precisa dos dois.

## Estrutura

```
lab/
├── Makefile
├── cmd/
│   ├── login-vulnerable/
│   ├── login-secure/
│   ├── hostile/             Servidores hostis
│   ├── crawler-vulnerable/
│   ├── crawler-secure/
│   ├── api-vulnerable/
│   └── api-secure/
└── internal/labdb/          Banco de mentira
```
