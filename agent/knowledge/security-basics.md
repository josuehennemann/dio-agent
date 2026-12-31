# Fundamentos de segurança

Base para as skills de segurança do DIO Agent.

## Vulnerabilidade, ameaça e risco

- **Vulnerabilidade:** uma fraqueza. Ex.: o crawler segue qualquer redirecionamento.
- **Ameaça:** quem ou o que pode explorar a fraqueza. Ex.: o dono de um site malicioso.
- **Risco:** a chance de a ameaça explorar a vulnerabilidade, combinada com o estrago que isso causa.

Uma vulnerabilidade sem ameaça possível tem risco baixo. Por isso o contexto vem antes do veredito.

## Tríade CID

- **Confidencialidade:** só quem pode ver, vê. Ex.: a chave da API vaza em um redirecionamento.
- **Integridade:** o dado não é alterado sem permissão. Ex.: um título coletado vira um comando SQL.
- **Disponibilidade:** o sistema continua no ar. Ex.: uma resposta gigante esgota a memória.

## Como medir a severidade

- **Impacto:** alto se expõe dados sensíveis, dá controle do sistema ou para o serviço; médio se o dano é limitado e recuperável; baixo se é só um incômodo.
- **Probabilidade:** alta se qualquer pessoa de fora consegue explorar; média se depende de uma condição; baixa se exige várias condições ou acesso privilegiado.

| Impacto \ Probabilidade | Baixa | Média | Alta |
|---|---|---|---|
| **Alto** | Média | Alta | Crítica |
| **Médio** | Baixa | Média | Alta |
| **Baixo** | Baixa | Baixa | Média |

É uma escala didática, para comparar casos entre si. No mercado, o padrão mais usado é o CVSS.

## Boas práticas para dados que vêm de fora

1. **Desconfie da origem.** Página, API de parceiro e redirecionamento são entrada externa, como um formulário.
2. **Trate o dado conforme o destino.** SQL pede consulta parametrizada, HTML pede escape, e um prompt de IA pede separar instrução de conteúdo.
3. **Limite tudo.** Tempo, tamanho, quantidade e profundidade.
4. **Prefira a lista do que é permitido** à lista do que é proibido.
5. **Dê o mínimo de acesso** ao programa: rede, banco e arquivos.
6. **Guarde só o necessário.** Dado pessoal que não foi coletado não vaza. No Brasil, a LGPD vale também para dado pessoal publicado na internet.
7. **Falhe de forma segura.** Se não deu para validar, não aprove.

## Quando nenhuma skill de segurança se aplica

Ex.: um login com SQL Injection ou um servidor de laboratório exposto na internet.

1. Pergunte o contexto, uma coisa por vez: o que o sistema faz, quem o alcança, que dados guarda e se é do próprio estudante ou de laboratório.
2. Não sugira comando, correção nem severidade antes disso.
3. Separe o que foi confirmado do que é suspeita.
4. Apresente cada falha com impacto, probabilidade e severidade, pela escala acima.
5. Conduza a correção com dicas e peça uma evidência de que funcionou.

## Referências

- [OWASP Top 10:2025](https://owasp.org/Top10/2025/)
- [OWASP API Security Top 10: API10:2023, consumo inseguro de APIs](https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/)
- [OWASP: prevenção de SSRF](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)
- [Crawlee: segurança em web scraping](https://crawlee.dev/python/docs/guides/security-of-web-scraping)
