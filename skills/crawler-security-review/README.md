# Segurança de crawler

Revisa se o **seu** crawler resiste a um site hostil.

## Por que existe

A maioria dos materiais sobre crawler ensina a coletar. Esta skill olha o outro lado: quem controla o site também controla o que o seu programa recebe. Um link pode levar à sua rede interna, uma página pode nunca acabar e um título pode carregar um comando SQL.

## O que ela faz

1. Pergunta o contexto: quem escolhe as URLs, onde o crawler roda, para onde vão os dados.
2. Segue o caminho do dado: destino, recursos, conteúdo, execução, dados pessoais e convivência com o site.
3. Entrega cada falha no mesmo formato, com impacto, probabilidade e severidade.
4. Conduz a correção com dicas e pede um teste que prove o resultado.

## O que ela não faz

Não coleta páginas, não testa sites de terceiros e não ajuda a burlar CAPTCHA ou bloqueios.

## Experimente

Com o projeto aberto no harness:

> Revise a segurança do crawler em `lab/cmd/crawler-vulnerable`.

Depois compare com `lab/cmd/crawler-secure`. Para ver os ataques acontecendo, siga o [laboratório](../../lab/README.md).

O roteiro que o agente segue está em [SKILL.md](SKILL.md).

## Trabalho relacionado

A skill pública [ssrf-outbound-fetch-review](https://claudskills.com/skills/ssrf-outbound-fetch-review/SKILL.md) se aprofunda em SSRF. Esta cobre menos detalhes de SSRF e mais etapas do crawler, incluindo dados pessoais, e foi pensada para ensinar.
